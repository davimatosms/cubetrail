import { screen, waitFor } from "@testing-library/react";
import { describeApproval } from "../../domain/approval";
import { buildApproval, buildMessage, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
import { MIN_READING_MS } from "./useDecisionShortcuts";

function serverWithApproval(approval = buildApproval()) {
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy: true })] })
    .on("GET /api/threads/t1/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t1/approvals", { approvals: [approval] });
}

it("abre a mudança ao lado e envia a decisão", async () => {
  const server = serverWithApproval().on("POST /api/approvals/a1/decision", buildApproval({ status: "approved" }));
  const user = renderApp(server, "/agents/coder");
  expect(await screen.findByRole("complementary", { name: "Change to guard.go" })).toHaveTextContent("maxSteps int");
  await user.click(screen.getByRole("button", { name: "Approve" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved" } }]);
});

it("não deixa responder o que já expirou e explica a recusa do servidor", async () => {
  const server = serverWithApproval().on("POST /api/approvals/a1/decision", new FakeError(409, "conflict", "this approval was already answered"));
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Reject" }));
  expect(await screen.findByText("this approval was already answered")).toBeInTheDocument();
  server.emit("approval.resolved", "t1", buildApproval({ status: "expired" }));
  server.on("GET /api/threads/t1/approvals", { approvals: [buildApproval({ status: "expired" })] });
  await waitFor(() => expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument());
});

it("mostra o comando inteiro, com caracteres invisíveis à vista", () => {
  const { question, facts } = describeApproval(buildApproval({ title: "Run command", details: { command: "ls \u202egnp", dir: "/projeto" } }));
  expect(question).toBe("Can I run command?");
  expect(facts).toEqual([
    { label: "Command", value: "ls \\u202egnp", isCode: true },
    { label: "Folder", value: "/projeto", isCode: true },
  ]);
});

it("lista no commit os arquivos sem comparação", () => {
  const { facts, files } = describeApproval(
    buildApproval({ title: "Make a commit", details: { branch: "main", message: "feat: x", files: [{ path: "a.go", change: "changed", diff: { added: 1, removed: 0, lines: [], truncated: false } }, { path: "logo.png", change: "created" }] } }),
  );
  expect(files.map(({ path }) => path)).toEqual(["a.go"]);
  expect(facts.at(-1)?.value).toBe("logo.png");
});

it("avisa quando o comando roda sem proteção", () => {
  const { question, facts } = describeApproval(
    buildApproval({ title: "Run a command with full access", details: { command: "ls", dir: "/projeto", unprotected: true, reason: "Needs Docker" } }),
  );
  expect(question).toBe("Can I run a command with full access?");
  expect(facts.map(({ label, value }) => `${label}: ${value}`)).toEqual([
    "Command: ls",
    "Folder: /projeto",
    "Can read and change any file on this computer: yes",
    "Why: Needs Docker",
  ]);
});

it("oferece permitir sempre só quando o servidor deixa", async () => {
  const approval = buildApproval({ tool_name: "shell_exec", title: "Run a command", details: { command: "npm test" }, can_always_allow: true });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", { ...approval, status: "approved" });
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Always allow in projeto" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved", always: true } }]);
  server.emit("approval.required", "t1", buildApproval());
  expect(await screen.findByRole("button", { name: "Approve" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Always allow in projeto" })).not.toBeInTheDocument();
});

it("mostra o plano e devolve o que a pessoa quer mudar", async () => {
  const approval = buildApproval({ tool_name: "plan_submit", title: "Follow this plan", details: { plan: "## Steps\n\nAdd a test" } });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", buildApproval({ ...approval, status: "rejected" }));
  const user = renderApp(server, "/agents/coder");
  expect(await screen.findByRole("heading", { name: "Steps" })).toBeInTheDocument();
  await user.type(screen.getByLabelText("What should change?"), "Use Go");
  await user.click(screen.getByRole("button", { name: "Send changes" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "rejected", comment: "Use Go" } }]);
});

it("liga o modo plano da conversa", async () => {
  const server = serverWithApproval().on("PATCH /api/threads/t1", buildThread("t1", "coder"));
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("button", { name: "Approve" });
  await user.click(screen.getByRole("button", { name: "Plan" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "PATCH /api/threads/t1", body: { plan_mode: true } }]));
  server.emit("plan_mode.changed", "t1", { plan_mode: true });
  await waitFor(() => expect(screen.getByRole("button", { name: "Plan" })).toHaveAttribute("aria-pressed", "true"));
});

it.each([
  { how: "uma opção", act: async (user: ReturnType<typeof renderApp>) => user.click(screen.getByRole("button", { name: "SQLite" })), comment: "SQLite" },
  { how: "outra resposta", act: async (user: ReturnType<typeof renderApp>) => user.type(screen.getByLabelText("Another answer"), "A file{Enter}"), comment: "A file" },
])("responde a pergunta do agente com $how", async ({ act, comment }) => {
  const approval = buildApproval({ tool_name: "ask_user", title: "Ask a question", details: { question: "Which database?", options: ["SQLite", "Postgres"] } });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", buildApproval({ ...approval, status: "approved", comment }));
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("heading", { name: "Which database?" });
  await act(user);
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved", comment } }]));
});

it("mostra o rascunho da skill antes de salvar", async () => {
  const approval = buildApproval({ tool_name: "skill_save", title: "Save the skill notes", details: { skill: { name: "notes", description: "Writes notes", steps: "## First\n\nGo" } } });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", buildApproval({ ...approval, status: "approved" }));
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("heading", { name: "Can I save the skill notes?" });
  expect(screen.getByRole("heading", { name: "First" })).toBeInTheDocument();
  expect(screen.getByText("Writes notes")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Approve" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved" } }]);
});

it("mostra quando a tarefa roda e deixa testar depois de aprovar", async () => {
  const details = { schedule: { id: "s1", title: "Review", prompt: "Review it", cron: "0 9 * * *", timezone: "America/Sao_Paulo" } };
  const approval = buildApproval({ tool_name: "schedule_create", title: "Schedule this task", details });
  const schedule = { id: "s1", thread_id: "t2", agent_id: "coder", title: "Review", prompt: "Review it", cron: "0 9 * * *", timezone: "America/Sao_Paulo", enabled: true, next_run_at: null, last_run: null };
  const request = buildMessage({ id: "m1", role: "agent", agent_id: "coder", tool_calls: [{ id: "c1", name: "schedule_create", arguments: {} }] });
  const server = serverWithApproval(approval)
    .on("GET /api/threads/t1/messages", { messages: [request], has_more: false })
    .on("GET /api/schedules", { schedules: [schedule] })
    .on("POST /api/schedules/s1/run", undefined);
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("heading", { name: "Can I schedule this task?" });
  expect(screen.getByText("Every day at 9:00, America/Sao Paulo time")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Test now" })).not.toBeInTheDocument();
  server.on("GET /api/threads/t1/approvals", { approvals: [{ ...approval, status: "approved" }] });
  server.emit("approval.resolved", "t1", { ...approval, status: "approved" });
  await user.click(await screen.findByRole("button", { name: "Test now" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/schedules/s1/run", body: undefined }]));
});

it("deixa mudar os textos antes de enviar a um app, e manda só o que mudou", async () => {
  const approval = buildApproval({ tool_name: "mail__send", title: "Use send in Mail", details: { app: "Mail", tool: "send", arguments: { to: "a@x.test", body: "Hi\u202e", copies: 2 } }, can_always_allow: true });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", { ...approval, status: "approved" });
  const user = renderApp(server, "/agents/coder");
  expect(await screen.findByText("Hi\\u202e")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Edit" }));
  expect(screen.queryByLabelText("copies")).not.toBeInTheDocument();
  await user.clear(screen.getByLabelText("body"));
  await user.type(screen.getByLabelText("body"), "Hello");
  await user.click(screen.getByRole("button", { name: "Approve with changes" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved", edits: { body: "Hello" } } }]);
});

it("mostra o que o revisor automático estranhou", async () => {
  renderApp(serverWithApproval(buildApproval({ concern: "Automatic reviewer: It deletes the folder." })), "/agents/coder");
  expect(await screen.findByText("Automatic reviewer: It deletes the folder.")).toBeInTheDocument();
});

const waitUntilRead = () => new Promise((resolve) => setTimeout(resolve, MIN_READING_MS + 50));

it.each([
  ["Enter", "approved"],
  ["Backspace", "rejected"],
])("%s com a tecla de comando responde ao pedido", async (key, decision) => {
  const server = serverWithApproval().on("POST /api/approvals/a1/decision", buildApproval({ status: "approved" }));
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("button", { name: "Approve" });
  await waitUntilRead();
  await user.keyboard(`{Control>}{${key}}{/Control}`);
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision } }]));
});

it("o atalho não responde sem querer", async () => {
  const server = serverWithApproval();
  const user = renderApp(server, "/agents/coder");
  await screen.findByRole("button", { name: "Approve" });
  await user.keyboard("{Control>}{Enter}{/Control}");
  await waitUntilRead();
  await user.keyboard("{Enter}{Backspace}");
  await user.type(screen.getByLabelText("Message Coder"), "espere");
  await user.keyboard("{Control>}{Backspace}{/Control}");
  expect(server.requests).toEqual([]);
});

it("o atalho não responde a um pedido que saiu da vista", async () => {
  const server = serverWithApproval();
  const user = renderApp(server, "/agents/coder");
  const card = await screen.findByRole("region", { name: /^Can I/ });
  vi.spyOn(card, "getBoundingClientRect").mockReturnValue(new DOMRect(0, 900, 300, 200));
  await waitUntilRead();
  await user.keyboard("{Control>}{Enter}{/Control}");
  expect(server.requests).toEqual([]);
});

it("mantém o foco no pedido quando o botão usado some", async () => {
  const approval = buildApproval({ tool_name: "mail__send", title: "Use send in Mail", details: { app: "Mail", tool: "send", arguments: { subject: "Oi" } } });
  const server = serverWithApproval(approval).on("POST /api/approvals/a1/decision", { ...approval, status: "approved" });
  const user = renderApp(server, "/agents/coder");
  const card = (await screen.findByRole("button", { name: "Approve" })).closest("section");
  await user.click(screen.getByRole("button", { name: "Edit" }));
  expect(screen.getByLabelText("subject")).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(card).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Approve" }));
  expect(card).toHaveFocus();
});
