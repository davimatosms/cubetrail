import { screen, waitFor, within } from "@testing-library/react";
import { describeActivity, type Activity } from "../../domain/activity";
import { startOfPeriod, type TokenUsage } from "../../domain/usage";
import { buildApproval, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const spend = (total: number): TokenUsage => ({ tokens_in: total - 100, tokens_out: 100, cached_tokens: (total - 100) / 2, total });
const none: TokenUsage = { tokens_in: 0, tokens_out: 0, cached_tokens: 0, total: 0 };
const usage = {
  total: spend(1500),
  agents: [{ agent_id: "coder", ...spend(1000) }, { agent_id: "apagado", ...spend(500) }],
  models: [{ origin: "local", provider: "ollama", model: "qwen", ...spend(1500) }],
  origins: { local: spend(1500), plan: none, key: none },
};
const entry: Activity = { id: "a1", kind: "answer", agent_id: "coder", thread_id: "t1", text: "## Done\n- **Changed** `guard.go`", status: "done", at: new Date().toISOString() };

function buildServer() {
  return new FakeServer().on("GET /api/usage", usage).on("GET /api/activity", { activity: [entry], next_cursor: "" });
}

it("mostra o histórico em uma linha e o consumo por agente e origem", async () => {
  renderApp(buildServer(), "/activity");
  expect(await screen.findByText("Done Changed guard.go")).toBeInTheDocument();
  expect(screen.getByRole("heading", { name: "Today" })).toBeInTheDocument();
  const panel = screen.getByRole("complementary", { name: "Usage" });
  expect(await within(panel).findByText("50% of what was read came from the cache", { exact: false })).toBeInTheDocument();
  expect(within(panel).getByText("Deleted agents")).toHaveTextContent("500");
  expect(within(panel).getByText("No usage")).toBeInTheDocument();
  expect(within(panel).getByText("qwen")).toBeInTheDocument();
  expect(within(panel).queryByText("With an API key")).not.toBeInTheDocument();
});

it("responde uma pendência ali mesmo, vendo o comando inteiro", async () => {
  const approval = buildApproval({ details: { command: "rm -rf build" } });
  const server = buildServer().on("GET /api/approvals", { approvals: [approval] }).on(`POST /api/approvals/${approval.id}/decision`, undefined);
  const user = renderApp(server, "/activity");
  const pending = await screen.findByRole("region", { name: "Waiting for you" });
  expect(within(pending).getByText("rm -rf build")).toBeInTheDocument();
  await user.click(within(pending).getByRole("button", { name: "Reject" }));
  await waitFor(() => expect(server.requests.at(-1)?.body).toEqual({ decision: "rejected" }));
});

it("descreve cada tipo e conta o período a partir da meia-noite", () => {
  expect(describeActivity({ ...entry, kind: "approval", status: "rejected", text: "Run a command" })).toBe("You rejected: Run a command");
  expect(describeActivity({ ...entry, kind: "schedule", status: "failed", text: "Tests" })).toBe("Scheduled task failed: Tests");
  expect(describeActivity({ ...entry, text: "2 * 3 in snake_case" })).toBe("2 3 in snake_case");
  expect(startOfPeriod(7, new Date(2026, 0, 3, 15))).toEqual(new Date(2025, 11, 28));
});
