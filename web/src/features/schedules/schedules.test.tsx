import { screen, waitFor, within } from "@testing-library/react";
import { describeFrequency, parseFrequency, toCron, type Schedule } from "../../domain/schedule";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const schedule: Schedule = {
  id: "s1", thread_id: "t1", agent_id: "coder", title: "Update", prompt: "Update it.", cron: "*/7 3 * * *", timezone: "America/Sao_Paulo", enabled: true, next_run_at: null,
  last_run: { id: "r1", scheduled_for: "2026-12-22T09:00:00Z", status: "waiting_approval", started_at: "2026-12-22T09:00:00Z", finished_at: null },
};

it("traduz a frequência nos dois sentidos e preserva o que não conhece", () => {
  const texts = { "0 9 * * *": "every day at 9:00", "30 18 * * 1-5": "weekdays at 18:30", "5 0 * * 0": "every Sunday at 0:05", "0 8 * * 1": "every Monday at 8:00", "0 8 * * 1,3": "Monday and Wednesday at 8:00", "0 * * * *": "every hour", "*/7 3 * * *": "custom schedule (*/7 3 * * *)" };
  for (const [cron, text] of Object.entries(texts)) {
    expect(describeFrequency(cron)).toBe(text);
    expect(toCron(parseFrequency(cron))).toBe(cron);
  }
});

it("fala de datas próximas em palavras", () => {
  const now = new Date(2026, 11, 23, 23, 30);
  const at = (day: number) => formatMoment(new Date(2026, 11, day, 9), now);
  expect([at(22), at(23), at(24), at(28), at(30), at(13)]).toEqual(["Yesterday, 09:00", "Today, 09:00", "Tomorrow, 09:00", "Monday, 09:00", "December 30, 09:00", "December 13, 09:00"]);
});

it("cria uma tarefa nos dias escolhidos", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [] }).on("POST /api/schedules", undefined);
  const user = renderApp(server, "/scheduled");
  await waitFor(() => expect(screen.getByRole("button", { name: "New task" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "New task" }));
  await user.type(screen.getByLabelText("Name"), "Review");
  await user.type(screen.getByLabelText("What to do"), "Review the code.");
  await user.selectOptions(screen.getByLabelText("Who does it"), "coder");
  await user.selectOptions(screen.getByLabelText("Frequency"), "weekly");
  await user.click(screen.getByRole("checkbox", { name: "Thursday" }));
  await user.click(screen.getByRole("button", { name: "Create task" }));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ body: { agent_id: "coder", title: "Review", cron: "0 9 * * 1,4", enabled: true } }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
});

it("pausa sem perder os outros campos e mostra quem espera resposta", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [schedule] }).on("PUT /api/schedules/s1", undefined);
  const user = renderApp(server, "/scheduled");
  const active = await screen.findByRole("region", { name: "Active" });
  expect(within(active).getByRole("link", { name: "Waiting for your answer" })).toBeInTheDocument();
  await user.click(within(active).getByRole("switch"));
  await waitFor(() => expect(server.requests[0]?.body).toEqual({ title: "Update", prompt: "Update it.", cron: "*/7 3 * * *", timezone: "America/Sao_Paulo", enabled: false }));
});

const github = {
  id: "g1", name: "GitHub", url: "https://api.githubcopilot.com/mcp/", trusts_read_only: true, agent_ids: ["coder"],
  tools: [{ name: "list_issues", description: "", read_only: true }, { name: "create_issue", description: "", read_only: false }],
};

it("cria uma tarefa que começa com um evento do GitHub", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [] }).on("GET /api/connections", { connections: [github] }).on("POST /api/schedules", undefined);
  const user = renderApp(server, "/scheduled");
  await waitFor(() => expect(screen.getByRole("button", { name: "New task" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "New task" }));
  await user.type(screen.getByLabelText("Name"), "Triage");
  await user.type(screen.getByLabelText("What to do"), "Sort the new issues.");
  await user.selectOptions(screen.getByLabelText("Who does it"), "coder");
  await user.selectOptions(screen.getByLabelText("When it starts"), "app");
  await user.selectOptions(await screen.findByLabelText("App"), "GitHub");
  const event = screen.getByLabelText("What to check");
  expect(within(event).queryByRole("option", { name: "create_issue" })).not.toBeInTheDocument();
  await user.selectOptions(event, "Issues");
  expect(screen.getByRole("button", { name: "Create task" })).toBeDisabled();
  await user.type(screen.getByLabelText("Repository"), "ana/shop");
  await user.click(screen.getByRole("button", { name: "Create task" }));
  await waitFor(() =>
    expect(server.requests[0]).toMatchObject({ body: { cron: "*/10 * * * *", trigger: { kind: "app", connection_id: "g1", tool: "list_issues", arguments: { owner: "ana", repo: "shop" } } } }),
  );
});

it("mostra o que a tarefa observa e por que a conferência falhou", async () => {
  const watching = { ...schedule, cron: "*/30 * * * *", trigger: { kind: "project" }, trigger_error: "the project folder must be a Git repository" };
  const server = new FakeServer().on("GET /api/schedules", { schedules: [watching] }).on("PUT /api/schedules/s1", undefined);
  const user = renderApp(server, "/scheduled");
  expect(await screen.findByText("Coder, when the project changes, checked every 30 minutes")).toBeInTheDocument();
  expect(screen.getByText(/must be a Git repository/)).toBeInTheDocument();
  await user.click(screen.getByRole("switch"));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ body: { enabled: false, trigger: { kind: "project" } } }));
});

it("liga o agente principal com o limite escolhido e não oferece outro", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [] }).on("POST /api/schedules", undefined);
  const user = renderApp(server, "/scheduled");
  const invitation = await screen.findByRole("region", { name: "Main agent" });
  await waitFor(() => expect(within(invitation).getByRole("button")).toBeEnabled());
  await user.click(within(invitation).getByRole("button"));
  await user.selectOptions(screen.getByLabelText("Who does it"), "coder");
  await user.clear(screen.getByLabelText("Token limit each time"));
  await user.type(screen.getByLabelText("Token limit each time"), "8000");
  server.on("GET /api/schedules", { schedules: [{ ...schedule, title: "Suggestions", suggest_tokens: 8000 }] });
  await user.click(screen.getByRole("button", { name: "Turn on" }));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ body: { agent_id: "coder", title: "Suggestions", suggest_tokens: 8000 } }));
  expect(await screen.findByText("Only suggests, up to 8,000 tokens each time")).toBeInTheDocument();
  expect(screen.queryByRole("region", { name: "Main agent" })).not.toBeInTheDocument();
});
