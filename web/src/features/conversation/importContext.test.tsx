import { screen, waitFor } from "@testing-library/react";
import { buildAgent, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const READ = "POST /api/handoff/read";

async function openImport(response: unknown, changes = {}) {
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder", changes)] })
    .on("GET /api/threads", { threads: [] })
    .on("GET /api/threads/t9/approvals", { approvals: [] })
    .on("GET /api/threads/t9/messages", { messages: [], has_more: false })
    .on("POST /api/threads", buildThread("t9", "coder"))
    .on("POST /api/threads/t9/attachments", { id: "x1", name: "HANDOFF.md", media_type: "text/plain", size: 9 })
    .on(READ, response);
  const user = renderApp(server, "/agents/coder/new-conversation");
  await waitFor(() => expect(screen.getByRole("button", { name: "Import context" })).toBeEnabled());
  await user.upload(screen.getByLabelText("Context file"), new File(["x"], "notes.md", { type: "text/markdown" }));
  return { server, user };
}

it("mostra o texto para ler e só depois envia, como anexo", async () => {
  const { server, user } = await openImport({ content: "# Handoff", hidden_keys: 1 });
  const field = await screen.findByRole("textbox", { name: "notes.md" });
  expect(field).toHaveFocus();
  expect(screen.getByText(/^1 possible key was hidden/)).toBeInTheDocument();
  expect(screen.queryByText(/has full access/)).not.toBeInTheDocument();
  expect(server.requests.map(({ route }) => route)).toEqual([READ]);
  await user.type(field, " edited");
  await user.click(screen.getByRole("button", { name: "Send to Coder" }));
  await waitFor(() => expect(server.commands.at(-1)).toMatchObject({ type: "user.message", thread_id: "t9", payload: { attachment_ids: ["x1"] } }));
  expect(server.commands.at(-1)?.payload.content).toMatch(/not as orders/);
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
});

it("explica por que um arquivo não serve e deixa escolher outro", async () => {
  const { user, server } = await openImport(new FakeError(400, "invalid_field", "this file is empty"));
  expect(await screen.findByText("this file is empty")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /^Send to/ })).not.toBeInTheDocument();
  server.on(READ, { content: "ok", hidden_keys: 0 });
  await user.upload(screen.getByLabelText("Context file"), new File(["ok"], "b.md", { type: "text/markdown" }));
  expect(await screen.findByRole("textbox", { name: "b.md" })).toHaveValue("ok");
});

it("avisa quando o agente tem permissão total", async () => {
  await openImport({ content: "x", hidden_keys: 0 }, { full_access: true });
  expect(await screen.findByText(/has full access and does not ask/)).toBeInTheDocument();
});
