import { screen, waitFor, within } from "@testing-library/react";
import { buildAgent, buildMessage, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const OPUS = { name: "opus", label: "Claude Opus", versions: [{ name: "claude-opus-5-6", label: "Opus 5.6" }, { name: "claude-opus-5-5", label: "Opus 5.5" }] };

function serverWithClaude(agent = buildAgent("coder", "Coder")) {
  return new FakeServer()
    .on("GET /api/agents", { agents: [agent] })
    .on("GET /api/claude-code", { installed: true, signed_in: true })
    .on("GET /api/claude-code/models", { models: [{ name: "default", label: "Claude, chosen by your plan" }, OPUS] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ content: "Hi", model: "claude-haiku-5-5" })], has_more: false });
}

it("mostra o modelo em uso e troca por uma versão exata", async () => {
  const chosen = buildAgent("coder", "Coder", { provider: "claude-code", model: "claude-opus-5-5" });
  const server = serverWithClaude().on("PATCH /api/agents/coder", chosen);
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Model: Auto · Haiku 5.5" }));
  expect(screen.getByRole("menuitem", { name: /^Automatic/ })).toHaveAttribute("aria-current", "true");
  await user.click(screen.getByRole("menuitem", { name: /^Opus/ }));
  await user.click(within(screen.getByRole("menu", { name: "Opus versions" })).getByRole("menuitem", { name: "Opus 5.5" }));
  expect(await screen.findByRole("button", { name: "Model: Opus 5.5" })).toBeInTheDocument();
  expect(server.requests).toEqual([{ route: "PATCH /api/agents/coder", body: { provider: "claude-code", model: "claude-opus-5-5" } }]);
  expect(screen.queryByRole("menu")).not.toBeInTheDocument();
});

it("anda pelas versões só com o teclado", async () => {
  const server = serverWithClaude().on("PATCH /api/agents/coder", buildAgent("coder", "Coder", { provider: "claude-code", model: "opus" }));
  const user = renderApp(server, "/agents/coder");
  (await screen.findByRole("button", { name: /^Model:/ })).focus();
  await user.keyboard("{Enter}{ArrowDown}{ArrowDown}{ArrowRight}");
  expect(screen.getByRole("menuitem", { name: /^Always the latest/ })).toHaveFocus();
  await user.keyboard("{ArrowLeft}");
  expect(screen.getByRole("menuitem", { name: /^Opus/ })).toHaveFocus();
  expect(screen.queryByRole("menu", { name: "Opus versions" })).not.toBeInTheDocument();
  await user.keyboard("{ArrowRight}{Enter}");
  expect(await screen.findByRole("button", { name: "Model: Opus 5.6" })).toHaveFocus();
});

it("explica quando a troca não foi salva", async () => {
  const server = serverWithClaude().on("PATCH /api/agents/coder", new FakeError(500, "internal", "Could not save"));
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: /^Model:/ }));
  await user.click(screen.getByRole("menuitem", { name: "Chosen by your plan" }));
  expect(await screen.findByText("Could not save")).toBeInTheDocument();
});

it("não mostra o seletor sem a conta do Claude", async () => {
  const user = renderApp(serverWithClaude().on("GET /api/claude-code", { installed: true, signed_in: false }), "/agents/coder");
  await user.type(await screen.findByLabelText("Message Coder"), "a");
  await waitFor(() => expect(screen.queryByRole("button", { name: /^Model:/ })).not.toBeInTheDocument());
});

it("a ficha do agente reconhece a versão exata escolhida na conversa", async () => {
  const server = serverWithClaude(buildAgent("coder", "Coder", { provider: "claude-code", model: "claude-opus-5-5" }))
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" });
  renderApp(server, "/agents/coder/edit");
  expect(await screen.findByRole("option", { name: "Opus 5.5" })).toBeInTheDocument();
});
