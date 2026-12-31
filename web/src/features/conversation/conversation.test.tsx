import { screen, waitFor } from "@testing-library/react";
import { buildAgent, buildMessage, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

function serverWithThread(busy = false) {
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy })] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "user", content: "Hi" })], has_more: false });
}

it("cria a conversa na primeira mensagem e envia o texto", async () => {
  const server = new FakeServer()
    .on("POST /api/threads", buildThread("t9", "coder"))
    .on("GET /api/threads/t9/approvals", { approvals: [] })
    .on("GET /api/threads/t9/messages", { messages: [], has_more: false });
  const user = renderApp(server, "/agents/coder");
  await user.type(await screen.findByLabelText("Message Coder"), "  Run the tests{Enter}");
  await waitFor(() => expect(server.commands).toEqual([{ type: "user.message", thread_id: "t9", payload: { content: "Run the tests", attachment_ids: [] } }]));
  expect(server.requests).toEqual([{ route: "POST /api/threads", body: { agent_id: "coder", title: "Run the tests" } }]);
  await waitFor(() => expect(screen.getByLabelText("Message Coder")).toHaveFocus()); // A tela é outra, mas a pessoa segue escrevendo.
});

it("mostra a resposta enquanto é escrita e não a repete quando termina", async () => {
  const server = serverWithThread();
  renderApp(server, "/agents/coder");
  await screen.findByText("Hi");
  server.emit("message.start", "t1", { message_id: "r1", agent_id: "coder", agent_slug: "coder" });
  server.emit("message.delta", "t1", { message_id: "r1", chunk: "Estou " });
  server.emit("message.delta", "t1", { message_id: "r1", chunk: "vendo" });
  expect(await screen.findByText("Estou vendo")).toBeInTheDocument();
  server.emit("message.created", "t1", buildMessage({ id: "r1", content: "Estou vendo tudo" }));
  expect(await screen.findByText("Estou vendo tudo")).toBeInTheDocument();
  expect(screen.queryByText("Estou vendo")).not.toBeInTheDocument();
});

it("mostra os três pontos até a resposta começar", async () => {
  const server = serverWithThread(true);
  renderApp(server, "/agents/coder");
  expect(await screen.findByTestId("thinking")).toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("Thinking…");
  server.emit("message.start", "t1", { message_id: "r1", agent_id: "coder", agent_slug: "coder" });
  server.emit("message.delta", "t1", { message_id: "r1", chunk: "Estou vendo" });
  expect(await screen.findByText("Estou vendo")).toBeInTheDocument();
  expect(screen.queryByTestId("thinking")).not.toBeInTheDocument();
});

it("para a resposta em andamento", async () => {
  const server = serverWithThread(true);
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Stop answer" }));
  expect(server.commands).toEqual([{ type: "thread.stop", thread_id: "t1", payload: {} }]);
  expect(screen.getByLabelText("Message Coder")).toHaveFocus(); // O botão some com a resposta.
});

it("aceita mensagens com o agente trabalhando e deixa mudar a fila", async () => {
  const server = serverWithThread(true)
    .on("GET /api/threads/t1/queue", { messages: [{ id: "q1", content: "Then the docs", steer: false, created_at: "2026-01-01T12:00:00Z" }] })
    .on("PATCH /api/threads/t1/queue/q1", undefined)
    .on("POST /api/threads/t1/queue/q1/send", undefined);
  const user = renderApp(server, "/agents/coder");
  await user.type(await screen.findByLabelText("Message Coder"), "One more{Enter}");
  await waitFor(() => expect(server.commands).toEqual([{ type: "user.message", thread_id: "t1", payload: { content: "One more", attachment_ids: [] } }]));

  await user.click(await screen.findByRole("button", { name: "Edit queued message" }));
  await user.type(screen.getByLabelText("Queued message"), " too");
  await user.click(screen.getByRole("button", { name: "Save" }));
  await user.click(await screen.findByRole("button", { name: "Send now" }));
  expect(server.requests).toEqual([
    { route: "PATCH /api/threads/t1/queue/q1", body: { content: "Then the docs too" } },
    { route: "POST /api/threads/t1/queue/q1/send", body: undefined },
  ]);

  server.emit("queue.updated", "t1", { messages: [] });
  await waitFor(() => expect(screen.queryByText("Next in line")).not.toBeInTheDocument());
});

it("não perde o texto quando está sem conexão", async () => {
  const server = serverWithThread();
  const user = renderApp(server, "/agents/coder");
  const composer = await screen.findByLabelText("Message Coder");
  server.disconnect();
  await user.type(composer, "importante{Enter}");
  expect(await screen.findByText(/Your message is still here/)).toBeInTheDocument();
  expect(composer).toHaveValue("importante");
});

it("troca de conversa e só descarta trabalho depois de avisar", async () => {
  let attempts = 0;
  const server = serverWithThread()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { title: "First" }), buildThread("t2", "coder", { title: "Second" })] })
    .on("GET /api/threads/t2/approvals", { approvals: [] })
    .on("GET /api/threads/t2/messages", { messages: [buildMessage({ content: "From the second" })], has_more: false })
    .on("DELETE /api/threads/t2", (_body: unknown, url: URL) => {
      attempts += 1;
      return url.searchParams.get("discard_work") === "true" ? undefined : new FakeError(409, "unsaved_work", "there is unsaved work");
    });
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Conversations" }));
  await user.click(screen.getByRole("menuitem", { name: /Second/ }));
  expect(await screen.findByText("From the second")).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Conversations" }));
  await user.click(screen.getByRole("menuitem", { name: /^Rename/ }));
  expect(screen.getByLabelText("Name")).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Close" }));
  await user.click(screen.getByRole("button", { name: "Conversations" }));
  await user.click(screen.getByRole("menuitem", { name: "Delete this conversation" }));
  await user.click(screen.getByRole("button", { name: "Delete" }));
  await user.click(await screen.findByRole("button", { name: "Delete and lose the changes" }));
  expect(await screen.findByText("Hi")).toBeInTheDocument();
  expect(attempts).toBe(2);
});

it("envia arquivos escolhidos e avisa quando o modelo não abre imagens", async () => {
  const server = serverWithThread(false)
    .on("GET /api/agents/coder/vision", { model: "qwen3:8b", images: false, pdfs: false })
    .on("POST /api/threads/t1/attachments", { id: "f1", name: "tela.png", media_type: "image/png", size: 3 });
  const user = renderApp(server, "/agents/coder");
  await screen.findByLabelText("Message Coder");
  await user.upload(screen.getByLabelText("Files to attach"), [new File(["png"], "tela.png", { type: "image/png" }), new File(["x"], "log.txt", { type: "text/plain" })]);
  expect(await screen.findByText(/qwen3:8b can't open images/)).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Remove log.txt" }));
  await user.click(screen.getByRole("button", { name: "Send message" }));
  await waitFor(() => expect(server.commands).toEqual([{ type: "user.message", thread_id: "t1", payload: { content: "", attachment_ids: ["f1"] } }]));
  expect(server.requests).toEqual([{ route: "POST /api/threads/t1/attachments", body: "tela.png" }]);
  await waitFor(() => expect(screen.queryByLabelText("Attached files")).not.toBeInTheDocument());

  server.emit("message.created", "t1", buildMessage({ id: "sent", role: "user", content: "", attachments: [{ id: "f1", name: "tela.png", media_type: "image/png", size: 3 }] }));
  expect(await screen.findByRole("img", { name: "tela.png" })).toHaveAttribute("src", "/api/attachments/f1");
});

it("mostra os comandos em segundo plano, a saída e para todos", async () => {
  const command = { id: "b1", command: "npm run dev", running: true, exit_code: 0 };
  const server = serverWithThread()
    .on("GET /api/threads/t1/background", { commands: [command, { ...command, id: "b2", command: "npm run watch" }] })
    .on("GET /api/threads/t1/background/b1/output", { output: "ready on 5173" })
    .on("POST /api/threads/t1/background/b1/stop", undefined)
    .on("POST /api/threads/t1/background/b2/stop", undefined);
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "npm run dev" }));
  expect(await screen.findByText("ready on 5173")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Stop all" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/threads/t1/background/b1/stop", "POST /api/threads/t1/background/b2/stop"]));
  server.emit("background.updated", "t1", { commands: [{ ...command, running: false, exit_code: -1 }] });
  await waitFor(() => expect(screen.queryByText("npm run dev")).not.toBeInTheDocument());
});

it("mostra o navegador aberto e a foto da página", async () => {
  const server = serverWithThread()
    .on("GET /api/threads/t1/browser", { url: "" })
    .on("POST /api/threads/t1/browser/show", undefined);
  const user = renderApp(server, "/agents/coder");
  await screen.findByText("Hi");
  server.emit("browser.updated", "t1", { url: "https://app.example.com/a" });
  expect(await screen.findByText("Browser open on app.example.com")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Show" }));
  await waitFor(() => expect(server.requests.at(-1)?.route).toBe("POST /api/threads/t1/browser/show"));
  server.emit("message.created", "t1", buildMessage({ id: "m8", position: 8, role: "agent", content: "", tool_calls: [{ id: "c1", name: "browser_photo", arguments: {} }] }));
  server.emit("message.created", "t1", buildMessage({ id: "m9", position: 9, role: "tool", content: "ok", tool_call_id: "c1", attachments: [{ id: "f2", name: "page.png", media_type: "image/png", size: 3 }] }));
  expect(await screen.findByRole("img", { name: "page.png" })).toBeInTheDocument();
  server.emit("browser.updated", "t1", { url: "" });
  await waitFor(() => expect(screen.queryByText("Browser open on app.example.com")).not.toBeInTheDocument());
});

it("guarda os comandos em uma linha que abre, e avisa se algum falhou", async () => {
  const server = serverWithThread().on("GET /api/threads/t1/messages", {
    messages: [
      buildMessage({ role: "user", content: "Hi" }),
      buildMessage({ content: "", tool_calls: [{ id: "c1", name: "shell_exec", arguments: { command: "go test" } }] }),
      buildMessage({ role: "tool", tool_call_id: "c1", content: "exit 1", status: "failed" }),
      buildMessage({ content: "The tests fail" }),
    ],
    has_more: false,
  });
  const user = renderApp(server, "/agents/coder");
  const line = await screen.findByText(/^1 step/);
  expect(line).toHaveTextContent("1 step· 1 failed");
  expect(screen.getByText("Ran go test")).not.toBeVisible();
  await user.click(line);
  expect(screen.getByText("Ran go test")).toBeVisible();
});

it("mostra os passos do trabalho e some quando terminam", async () => {
  const server = serverWithThread(true);
  renderApp(server, "/agents/coder");
  await screen.findByText("Hi");
  server.emit("todos.updated", "t1", { todos: [{ text: "Read the code", status: "done" }, { text: "Fix the bug", status: "in_progress" }] });
  expect(await screen.findByText("1 of 2 steps done")).toBeInTheDocument();
  expect(screen.getByText("Fix the bug")).toBeInTheDocument();
  server.emit("todos.updated", "t1", { todos: [{ text: "Read the code", status: "done" }, { text: "Fix the bug", status: "done" }] });
  await waitFor(() => expect(screen.queryByText("Fix the bug")).not.toBeInTheDocument());
});

it("com o agente parado, nenhum passo parece em andamento e a lista pode ser dispensada", async () => {
  const todos = [{ text: "Read the code", status: "done" as const }, { text: "Fix the bug", status: "in_progress" as const }];
  const server = serverWithThread().on("GET /api/threads", { threads: [buildThread("t1", "coder", { todos })] }).on("DELETE /api/threads/t1/todos", undefined);
  const user = renderApp(server, "/agents/coder");
  expect(await screen.findByText("Stopped with 1 of 2 steps done")).toBeInTheDocument();
  expect(screen.queryByText("In progress:")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Dismiss steps" }));
  expect(server.requests.at(-1)?.route).toBe("DELETE /api/threads/t1/todos");
  server.emit("todos.updated", "t1", { todos: [] });
  await waitFor(() => expect(screen.queryByText("Fix the bug")).not.toBeInTheDocument());
  expect(screen.getByLabelText("Message Coder")).toHaveFocus();
});

it("mostra as partes do trabalho feitas ao mesmo tempo", async () => {
  const server = serverWithThread(true).on("GET /api/threads/t1/subtasks", { subtasks: [{ id: "s1", title: "Check the API", status: "running" }] });
  renderApp(server, "/agents/coder");
  expect(await screen.findByText("Check the API")).toBeInTheDocument();
  server.emit("subtasks.updated", "t1", { subtasks: [] });
  await waitFor(() => expect(screen.queryByText("Check the API")).not.toBeInTheDocument());
});

it("volta a uma mensagem e devolve o texto para editar", async () => {
  const server = serverWithThread()
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ id: "q1", role: "user", content: "Try this" })], has_more: false })
    .on("POST /api/threads/t1/rewind", buildThread("t1", "coder"));
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Go back to this message" }));
  expect(screen.getByText(/Files don’t go back/)).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Go back" }));
  await waitFor(() => expect(screen.getByLabelText("Message Coder")).toHaveValue("Try this"));
  expect(server.requests).toEqual([{ route: "POST /api/threads/t1/rewind", body: { message_id: "q1" } }]);
});

it("ramifica e abre a conversa nova com o texto", async () => {
  const server = serverWithThread()
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ id: "q1", role: "user", content: "Try this" })], has_more: false })
    .on("GET /api/threads/t2/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t2/approvals", { approvals: [] })
    .on("POST /api/threads/t1/branch", buildThread("t2", "coder", { title: "Tests (branch)" }));
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Branch from this message" }));
  await user.click(screen.getByRole("button", { name: "Create conversation" }));
  expect(await screen.findAllByText("Tests (branch)")).not.toHaveLength(0);
  expect(screen.getByLabelText("Message Coder")).toHaveValue("Try this");
});

it("preenche o campo com a sugestão, sem enviar nem apagar o que já foi escrito", async () => {
  const server = new FakeServer().on("GET /api/agents", { agents: [buildAgent("coder", "Coder", { role: "Writes the code" })] }).on("GET /api/threads", { threads: [] });
  const user = renderApp(server, "/agents/coder/new-conversation");
  await user.type(await screen.findByLabelText("Message Coder"), "Oi.");
  await user.click(screen.getByRole("button", { name: /Find and fix a bug/ }));
  expect(screen.getByLabelText("Message Coder")).toHaveValue("Oi.\nFind and fix this bug. What goes wrong: ");
  await user.keyboard("o login");
  expect(screen.getByLabelText("Message Coder")).toHaveValue("Oi.\nFind and fix this bug. What goes wrong: o login");
  expect(server.commands).toEqual([]);
  expect(server.requests).toEqual([]);
});

it("avisa na conversa que a permissão total está ligada", async () => {
  const server = serverWithThread().on("GET /api/agents", { agents: [{ ...buildAgent("coder", "Coder"), full_access: true }] });
  renderApp(server, "/agents/coder");
  expect(await screen.findByRole("link", { name: "Full access is on" })).toHaveAttribute("href", "/agents/coder/edit");
});

it("não mostra o aviso com a permissão total desligada", async () => {
  renderApp(serverWithThread(), "/agents/coder");
  await screen.findByText("Hi");
  expect(screen.queryByRole("link", { name: "Full access is on" })).not.toBeInTheDocument();
});

it("mostra o que volta antes de desfazer e o resultado depois", async () => {
  const asked = buildMessage({ id: "m1", role: "user", content: "Change it" });
  const files = [{ path: "a.go", effect: "restore" }, { path: "b.go", effect: "delete" }, { path: "README.md", effect: "changed" }];
  const server = serverWithThread()
    .on("GET /api/threads/t1/messages", { messages: [asked, buildMessage({ content: "Done" })], has_more: false })
    .on("GET /api/threads/t1/changes", { answers: [{ message_id: "m1", files: 3, restored: 0, kept: 0 }] })
    .on("GET /api/threads/t1/changes/m1", { files })
    .on("POST /api/threads/t1/changes/m1/undo", { answers: [{ message_id: "m1", files: 3, restored: 2, kept: 1 }] });
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Undo 3 files changed" }));
  expect(await screen.findByText("Changed again after this answer. It stays as it is")).toBeInTheDocument();
  expect(screen.getByText("What commands changed does not go back.")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Undo 2 files" }));
  expect(await screen.findByText("2 files are back to how they were · 1 kept")).toBeInTheDocument();
  expect(screen.getByLabelText("Message Coder")).toHaveFocus();
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

it("não deixa desfazer enquanto o agente trabalha, nem quando nada pode voltar", async () => {
  const server = serverWithThread(true)
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ id: "m1", role: "user", content: "A" }), buildMessage({ content: "Done" }), buildMessage({ id: "m2", role: "user", content: "B" })], has_more: false })
    .on("GET /api/threads/t1/changes", { answers: [{ message_id: "m1", files: 1, restored: 0, kept: 0 }] })
    .on("GET /api/threads/t1/changes/m1", { files: [{ path: "a.go", effect: "changed" }] });
  const user = renderApp(server, "/agents/coder");
  expect(await screen.findByText("1 file changed")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /^Undo/ })).not.toBeInTheDocument();
  server.on("GET /api/threads", { threads: [buildThread("t1", "coder")] });
  server.emit("thread.status", "t1", { busy: false });
  await user.click(await screen.findByRole("button", { name: "Undo 1 file changed" }));
  expect(await screen.findByRole("button", { name: "Nothing to undo" })).toBeDisabled();
});
