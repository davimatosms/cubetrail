import { screen, waitFor } from "@testing-library/react";
import { buildMessage, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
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

it("troca de conversa e só descarta trabalho depois de avisar", async () => {
  let attempts = 0;
  const server = serverWithThread()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { title: "Primeira" }), buildThread("t2", "coder", { title: "Segunda" })] })
    .on("GET /api/threads/t2/approvals", { approvals: [] })
    .on("GET /api/threads/t2/messages", { messages: [buildMessage({ content: "Da segunda" })], has_more: false })
    .on("DELETE /api/threads/t2", (_body: unknown, url: URL) => {
      attempts += 1;
      return url.searchParams.get("discard_work") === "true" ? undefined : new FakeError(409, "unsaved_work", "há trabalho não salvo");
    });
  const user = renderApp(server, "/agentes/coder");
  await user.click(await screen.findByRole("button", { name: "Conversas" }));
  await user.click(screen.getByRole("menuitem", { name: /Segunda/ }));
  expect(await screen.findByText("Da segunda")).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Conversas" }));
  await user.click(screen.getByRole("menuitem", { name: "Apagar esta conversa" }));
  await user.click(screen.getByRole("button", { name: "Apagar" }));
  await user.click(await screen.findByRole("button", { name: "Apagar e perder as mudanças" }));
  expect(await screen.findByText("Oi")).toBeInTheDocument();
  expect(attempts).toBe(2);
});
