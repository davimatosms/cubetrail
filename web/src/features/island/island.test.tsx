import { act, screen, waitFor } from "@testing-library/react";
import { describeApproval } from "../../domain/approval";
import { canAnswerOnIsland, findIslandEntries } from "../../domain/island";
import { buildAgent, buildApproval, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
import type { MacMessage, MacState } from "./useMac";

const coder = buildAgent("coder", "Coder");
const reviewer = buildAgent("reviewer", "Reviewer");
const command = buildApproval({ id: "ap1", agent_id: "coder", thread_id: "t1", title: "Run a command", tool_name: "shell_exec", details: { command: "npm test" } });

function openIsland(server: FakeServer, changes: Partial<MacState> = {}) {
  const messages: MacMessage[] = [];
  vi.stubGlobal("webkit", { messageHandlers: { island: { postMessage: (message: MacMessage) => messages.push(message) } } });
  const user = renderApp(server, "/island");
  const tell = (state: Partial<MacState>) =>
    act(() => window.dispatchEvent(new CustomEvent("cubetrail:island", { detail: { notch: 180, height: 32, isAppActive: false, isHovering: false, ...state } })));
  tell(changes);
  return { user, messages, tell };
}

function buildServer(busy: boolean) {
  return new FakeServer().on("GET /api/agents", { agents: [coder, reviewer] }).on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy })] });
}

it("põe quem espera pela pessoa na frente e cada agente uma vez", () => {
  const threads = [buildThread("t2", "reviewer", { busy: true }), buildThread("t1", "coder", { busy: true }), buildThread("t3", "coder")];
  const entries = findIslandEntries([coder, reviewer], threads, [command], ["t3"]);
  expect(entries.map(({ agent, approval }) => [agent.id, approval?.id])).toEqual([["coder", "ap1"], ["reviewer", undefined]]);
});

it("só deixa responder ao que cabe inteiro na ilha", () => {
  const can = (details: unknown, concern?: string) => canAnswerOnIsland(describeApproval({ ...command, details }), concern);
  expect(can({ command: "npm test" })).toBe(true);
  expect(can({ command: "npm test" }, "It deletes files")).toBe(false);
  expect(can({ command: "a".repeat(300) })).toBe(false);
  expect(can({ command: "a\n\n\n\n\nrm -rf ." })).toBe(false);
  expect(can({ plan: "1. Read" })).toBe(false);
  expect(can({ question: "Which one?", options: ["A", "B"] })).toBe(false);
});

it("sem ninguém trabalhando, não mostra nada", async () => {
  const { messages } = openIsland(buildServer(false));
  await waitFor(() => expect(messages.at(-1)).toEqual({ left: 0, width: 0, height: 0 }));
});

it("mostra quem trabalha e abre a conversa pela lista", async () => {
  const { user, messages, tell } = openIsland(buildServer(true));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Coder:"));
  expect(messages.at(-1)).toMatchObject({ left: 134, width: 330 });
  tell({ isHovering: true });
  await user.click(screen.getByRole("button", { name: /Coder/ }));
  expect(messages.at(-1)).toEqual({ open: "/agents/coder/conversations/t1" });
});

it("abre sozinha com um pedido, espera a leitura e guarda quando o mouse sai", async () => {
  const server = buildServer(true).on("GET /api/approvals", { approvals: [command] }).on("POST /api/approvals/ap1/decision", {});
  const { user, tell } = openIsland(server);
  const approve = await screen.findByRole("button", { name: "Approve" });
  expect(screen.getByText("npm test")).toBeInTheDocument();
  expect(approve).toBeDisabled();
  tell({ isHovering: true });
  tell({ isHovering: false });
  expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument();
  expect(screen.getByRole("status")).toHaveTextContent("Needs you");
  tell({ isHovering: true });
  await waitFor(() => expect(screen.getByRole("button", { name: "Approve" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "Approve" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/ap1/decision", body: { decision: "approved" } }]);
});

it("com o CubeTrail à frente, o pedido não abre a ilha", async () => {
  openIsland(buildServer(true).on("GET /api/approvals", { approvals: [command] }), { isAppActive: true });
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Needs you"));
  expect(screen.queryByRole("button", { name: "Approve" })).not.toBeInTheDocument();
});

it("some quando a pessoa desliga em Settings", async () => {
  const server = buildServer(true);
  openIsland(server);
  await screen.findByRole("status");
  server.on("GET /api/settings", { animations: true, island: false });
  act(() => server.emit("settings.updated", "", {}));
  await waitFor(() => expect(screen.queryByRole("status")).not.toBeInTheDocument());
});

it("mostra um agente criado depois que a ilha abriu", async () => {
  const server = buildServer(true).on("GET /api/agents", { agents: [reviewer] });
  const { messages } = openIsland(server);
  await waitFor(() => expect(messages.at(-1)).toEqual({ left: 0, width: 0, height: 0 }));
  server.on("GET /api/agents", { agents: [coder, reviewer] });
  act(() => server.emit("agents.updated", "", {}));
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Coder:"));
});
