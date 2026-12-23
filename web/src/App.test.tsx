import { screen, within } from "@testing-library/react";
import { buildApproval, buildMessage, buildThread, FakeError, FakeServer } from "./test/fakeServer";
import { renderApp } from "./test/renderApp";

it("abre direto no primeiro agente e mostra a última mensagem de cada um", async () => {
  const server = new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { preview: "Rode os testes", preview_role: "user" })] })
    .on("GET /api/approvals", { approvals: [buildApproval()] });
  renderApp(server, "/");
  expect(await screen.findByRole("heading", { level: 1, name: "Arquiteto" })).toBeInTheDocument();
  const coder = await screen.findByRole("link", { name: /Coder/ });
  expect(within(coder).getByText("Você: Rode os testes")).toBeInTheDocument();
  expect(within(coder).getByText("Esperando sua resposta")).toBeInTheDocument();
});

it("mostra o histórico salvo", async () => {
  const server = new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "user", content: "Oi" }), buildMessage({ content: "Olá, **tudo** certo" })], has_more: false });
  renderApp(server, "/agentes/coder");
  expect(await screen.findByText("Oi")).toBeInTheDocument();
  expect(screen.getByText("tudo").tagName).toBe("STRONG");
});

it("explica quando a sessão terminou", async () => {
  renderApp(new FakeServer().on("GET /api/agents", new FakeError(401, "unauthenticated", "abra pelo endereço")), "/");
  expect(await screen.findByRole("heading", { name: "Esta sessão terminou" })).toBeInTheDocument();
});

it("avisa quando perde a conexão", async () => {
  const server = new FakeServer();
  renderApp(server, "/agentes/coder");
  await screen.findByRole("heading", { level: 1, name: "Coder" });
  server.disconnect();
  expect(screen.getByText(/Sem conexão com o CubeTrail/)).toBeInTheDocument();
});
