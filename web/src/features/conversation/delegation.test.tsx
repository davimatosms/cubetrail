import { screen, within } from "@testing-library/react";
import { buildMessage, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const asked = buildThread("t1", "arquiteto");
const received = buildThread("t2", "coder", { busy: true, task_from: "arquiteto", updated_at: "2026-01-03T12:00:00Z" });

function buildServer() {
  return new FakeServer()
    .on("GET /api/threads", { threads: [received, asked] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "event", agent_id: "arquiteto", content: "Architect handed a task to Coder", linked_thread_id: "t2" })], has_more: false })
    .on("GET /api/threads/t2/messages", { messages: [buildMessage({ thread_id: "t2", agent_id: "arquiteto", content: "Fix the login.", linked_thread_id: "t1" })], has_more: false })
    .on("PATCH /api/agents/coder/listing", undefined);
}

it("avisa da tarefa nova na lista e leva até a conversa de quem recebeu", async () => {
  const user = renderApp(buildServer(), "/agents/arquiteto/conversations/t1");
  expect(await screen.findByText("New task from Architect")).toBeInTheDocument();
  expect(within(screen.getByRole("navigation", { name: "Main" })).getByRole("img", { name: "New" })).toBeInTheDocument();
  await user.click(await screen.findByRole("link", { name: "Open conversation" }));
  expect(await screen.findByText("Fix the login.")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "See where it came from" })).toHaveAttribute("href", "/agents/arquiteto/conversations/t1");
});

it("não oferece o atalho quando a outra conversa foi apagada", async () => {
  renderApp(buildServer().on("GET /api/threads", { threads: [asked] }), "/agents/arquiteto/conversations/t1");
  expect(await screen.findByText(/Architect handed a task to Coder/)).toBeInTheDocument();
  expect(screen.queryByRole("link", { name: "Open conversation" })).not.toBeInTheDocument();
});
