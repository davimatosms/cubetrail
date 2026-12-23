import { screen, waitFor } from "@testing-library/react";
import { buildMessage, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

function serverWithThread(busy = false) {
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy })] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "user", content: "Oi" })], has_more: false });
}

it("cria a conversa na primeira mensagem e envia o texto", async () => {
  const server = new FakeServer()
    .on("POST /api/threads", buildThread("t9", "coder"))
    .on("GET /api/threads/t9/approvals", { approvals: [] })
    .on("GET /api/threads/t9/messages", { messages: [], has_more: false });
  const user = renderApp(server, "/agentes/coder");
  await user.type(await screen.findByLabelText("Mensagem para Coder"), "  Rode os testes{Enter}");
  await waitFor(() => expect(server.commands).toEqual([{ type: "user.message", thread_id: "t9", payload: { content: "Rode os testes" } }]));
  expect(server.requests).toEqual([{ route: "POST /api/threads", body: { agent_id: "coder", title: "Rode os testes" } }]);
});

it("mostra a resposta enquanto é escrita e não a repete quando termina", async () => {
  const server = serverWithThread();
  renderApp(server, "/agentes/coder");
  await screen.findByText("Oi");
  server.emit("message.start", "t1", { message_id: "r1", agent_id: "coder", agent_slug: "coder" });
  server.emit("message.delta", "t1", { message_id: "r1", chunk: "Estou " });
  server.emit("message.delta", "t1", { message_id: "r1", chunk: "vendo" });
  expect(await screen.findByText("Estou vendo")).toBeInTheDocument();
  server.emit("message.created", "t1", buildMessage({ id: "r1", content: "Estou vendo tudo" }));
  expect(await screen.findByText("Estou vendo tudo")).toBeInTheDocument();
  expect(screen.queryByText("Estou vendo")).not.toBeInTheDocument();
});

it("para a resposta em andamento", async () => {
  const server = serverWithThread(true);
  const user = renderApp(server, "/agentes/coder");
  await user.click(await screen.findByRole("button", { name: "Parar resposta" }));
  expect(server.commands).toEqual([{ type: "thread.stop", thread_id: "t1", payload: {} }]);
});

it("não perde o texto quando está sem conexão", async () => {
  const server = serverWithThread();
  const user = renderApp(server, "/agentes/coder");
  const composer = await screen.findByLabelText("Mensagem para Coder");
  server.disconnect();
  await user.type(composer, "importante{Enter}");
  expect(await screen.findByText(/Sua mensagem continua aqui/)).toBeInTheDocument();
  expect(composer).toHaveValue("importante");
});
