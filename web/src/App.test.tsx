import { screen, within } from "@testing-library/react";
import { buildApproval, buildMessage, buildThread, FakeError, FakeServer } from "./test/fakeServer";
import { renderApp } from "./test/renderApp";

it("abre direto no primeiro agente e mostra a última mensagem de cada um", async () => {
  const server = new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder"), buildThread("t2", "arquiteto", { preview: "Run the tests", preview_role: "user" })] })
    .on("GET /api/threads/t2/approvals", { approvals: [] })
    .on("GET /api/threads/t2/messages", { messages: [], has_more: false })
    .on("GET /api/approvals", { approvals: [buildApproval()] });
  renderApp(server, "/");
  expect(await screen.findByRole("heading", { level: 1, name: "Architect" })).toBeInTheDocument();
  const coder = await screen.findByRole("link", { name: /Coder/ });
  expect(await screen.findByText("You: Run the tests")).toBeInTheDocument();
  expect(await within(coder).findByText("Needs you")).toBeInTheDocument();
});

it("mostra o histórico salvo", async () => {
  const server = new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "user", content: "Hi" }), buildMessage({ content: "Hello, **all** good" })], has_more: false });
  renderApp(server, "/agents/coder");
  expect(await screen.findByText("Hi")).toBeInTheDocument();
  expect(screen.getByText("all").tagName).toBe("STRONG");
});

it("explica quando a sessão terminou", async () => {
  renderApp(new FakeServer().on("GET /api/agents", new FakeError(401, "unauthenticated", "open it from the address")), "/");
  expect(await screen.findByRole("heading", { name: "This session has ended" })).toBeInTheDocument();
});

it("avisa quando perde a conexão", async () => {
  const server = new FakeServer();
  renderApp(server, "/agents/coder");
  await screen.findByRole("heading", { level: 1, name: "Hi, I'm Coder" });
  server.disconnect();
  expect(screen.getByText(/No connection to CubeTrail/)).toBeInTheDocument();
});
