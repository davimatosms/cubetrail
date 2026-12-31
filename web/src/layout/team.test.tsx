import { act, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { JUST_FINISHED_MS } from "../api/liveEvents";
import { buildAgent, buildApproval, buildMessage, buildThread, FakeServer } from "../test/fakeServer";
import { renderApp } from "../test/renderApp";

afterEach(() => vi.useRealTimers());

const recent = { updated_at: "2026-01-03T12:00:00Z" };

it("põe os fixados primeiro, marca o que é novo e guarda os ocultos", async () => {
  const agents = [buildAgent("coder", "Coder"), buildAgent("devops", "DevOps", { pinned: true }), buildAgent("reviewer", "Reviewer", { hidden: true })];
  const server = new FakeServer()
    .on("GET /api/agents", { agents })
    .on("GET /api/threads", { threads: [buildThread("t1", "devops", recent)] })
    .on("PATCH /api/agents/devops/listing", { ...agents[1], pinned: false });
  const user = renderApp(server, "/settings");
  const links = await screen.findAllByRole("link", { name: /Coder|DevOps|Reviewer/ });
  expect(links.map((link) => link.textContent)).toEqual([expect.stringContaining("DevOps"), expect.stringContaining("Coder")]);
  expect(await within(screen.getByRole("link", { name: /DevOps/ })).findByRole("img", { name: "New" })).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Options of DevOps" }));
  await user.click(screen.getByRole("menuitem", { name: "Unpin" }));
  expect(server.requests).toEqual([{ route: "PATCH /api/agents/devops/listing", body: { pinned: false } }]);

  await user.click(screen.getByRole("button", { name: "Hidden (1)" }));
  expect(screen.getByRole("link", { name: /Reviewer/ })).toBeInTheDocument();
});

it("traz de volta o agente oculto que espera a pessoa", async () => {
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder", { hidden: true })] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/approvals", { approvals: [buildApproval({ thread_id: "t1" })] });
  renderApp(server, "/settings");
  expect(await screen.findByText("Needs you")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Hidden/ })).not.toBeInTheDocument();
});

it("abrir o agente conta como ler", async () => {
  const agent = buildAgent("coder", "Coder");
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [agent] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", recent)] })
    .on("PATCH /api/agents/coder/listing", { ...agent, seen_at: "2026-01-04T12:00:00Z" });
  renderApp(server, "/agents/coder");
  await waitFor(() => expect(server.requests).toEqual([{ route: "PATCH /api/agents/coder/listing", body: { unread: false } }]));
  await waitFor(() => expect(screen.queryByRole("img", { name: "New" })).not.toBeInTheDocument());
});

it("mostra na lista e na conversa o que o agente faz, do pedido ao fim", async () => {
  let thread = buildThread("t1", "coder");
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] })
    .on("GET /api/threads", () => ({ threads: [thread] }))
    .on("GET /api/threads/t1/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t1/approvals", { approvals: [] });
  renderApp(server, "/agents/coder");
  await screen.findByRole("status");
  const states = () => [...document.querySelectorAll(":is(.mascot, .agent-avatar)[data-state]")].map((mascot) => mascot.getAttribute("data-state"));
  await waitFor(() => expect(states()).toEqual(["idle", "idle"]));

  thread = { ...thread, busy: true };
  server.emit("thread.status", "t1", { busy: true });
  await waitFor(() => expect(states()).toEqual(["thinking", "thinking"]));
  const call = { id: "c1", name: "shell_exec", arguments: { command: "go test" } };
  server.emit("message.created", "t1", buildMessage({ content: "", tool_calls: [call] }));
  server.emit("tool.call", "t1", { tool_call_id: "c1", agent_id: "coder", tool_name: "shell_exec", args: call.arguments });
  await waitFor(() => expect(states()).toEqual(["working", "working"]));
  expect(screen.getAllByText("Running a command…")).toHaveLength(2);
  expect(document.querySelectorAll("[data-work=run]")).toHaveLength(1);
  server.emit("tool.result", "t1", { tool_call_id: "c1", status: "complete", preview: "ok" });
  server.emit("message.created", "t1", buildMessage({ role: "tool", tool_call_id: "c1", content: "ok" }));
  // A ferramenta terminou na hora, mas o objeto fica o bastante para ser visto, na lista e na conversa.
  expect(screen.queryByText("Ran go test")).not.toBeInTheDocument();
  expect(states()).toEqual(["working", "working"]);
  expect(document.querySelector("[data-work=run]")).not.toBeNull();
  await waitFor(() => expect(states()).toEqual(["thinking", "thinking"]), { timeout: 2000 });
  expect(document.querySelector("[data-work]")).toBeNull();

  vi.useFakeTimers({ shouldAdvanceTime: true });
  server.emit("message.created", "t1", buildMessage({ content: "Pronto" }));
  thread = { ...thread, busy: false };
  server.emit("thread.status", "t1", { busy: false });
  await waitFor(() => expect(states()).toEqual(["done", "done"]));
  act(() => vi.advanceTimersByTime(JUST_FINISHED_MS));
  await waitFor(() => expect(states()).toEqual(["idle", "idle"]));
});

it("não comemora um trabalho que falhou ou que a pessoa parou", async () => {
  let thread = buildThread("t1", "coder", { busy: true });
  const server = new FakeServer().on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] }).on("GET /api/threads", () => ({ threads: [thread] }));
  renderApp(server, "/settings");
  const state = () => document.querySelector(":is(.mascot, .agent-avatar)[data-state]")?.getAttribute("data-state");
  await waitFor(() => expect(state()).toBe("working"));

  server.emit("message.created", "t1", buildMessage({ content: "Pela metade", status: "stopped" }));
  thread = { ...thread, busy: false };
  server.emit("thread.status", "t1", { busy: false });
  await waitFor(() => expect(state()).toBe("idle"));

  thread = { ...thread, failed: true };
  server.emit("message.created", "t1", buildMessage({ role: "event", content: "Coder could not finish", status: "failed" }));
  server.emit("thread.status", "t1", { busy: false });
  await waitFor(() => expect(state()).toBe("error"));
});

it("diz na conversa o que o agente faz quando a página abre no meio do trabalho", async () => {
  const reading = buildMessage({ tool_calls: [{ id: "c1", name: "fs_read", arguments: { path: "guard.go" } }] });
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy: true })] })
    .on("GET /api/threads/t1/messages", { messages: [reading], has_more: false })
    .on("GET /api/threads/t1/approvals", { approvals: [] });
  renderApp(server, "/agents/coder");
  await waitFor(() => expect(screen.getByRole("status")).toHaveTextContent("Reading…"));
  expect(document.querySelector("[data-work=read]")).not.toBeNull();
});
