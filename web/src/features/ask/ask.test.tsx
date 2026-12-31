import { act, screen, waitFor } from "@testing-library/react";
import { buildAgent, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
import type { AskMessage } from "./useAskWindow";

function openAsk(server = new FakeServer()) {
  const messages: AskMessage[] = [];
  vi.stubGlobal("webkit", { messageHandlers: { ask: { postMessage: (message: AskMessage) => messages.push(message) }, dictation: { postMessage: () => {} } } });
  server
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder"), buildAgent("reviewer", "Reviewer")] })
    .on("GET /api/threads", { threads: [] })
    .on("POST /api/threads", buildThread("t9", "reviewer"));
  return { user: renderApp(server, "/ask"), messages, server };
}

afterEach(() => vi.unstubAllGlobals());

it("envia ao agente escolhido, avisa e abre a conversa", async () => {
  const { user, messages, server } = openAsk();
  const input = await screen.findByRole("textbox", { name: "Your request" });
  expect(input).toHaveFocus();
  await waitFor(() => expect(messages).toContainEqual({ shortcut: "Alt+Shift+Space" }));
  await user.selectOptions(screen.getByRole("combobox", { name: "Agent" }), "Reviewer");
  await screen.findByText("in projeto");
  await user.type(input, "Check the login{Enter}");
  expect(await screen.findByText("Sent to Reviewer")).toBeInTheDocument();
  expect(server.commands.at(-1)).toMatchObject({ type: "user.message", thread_id: "t9", payload: { content: "Check the login" } });
  await user.click(screen.getByRole("button", { name: "Open conversation" }));
  expect(messages.at(-1)).toEqual({ open: "/agents/reviewer/conversations/t9" });
  act(() => void window.dispatchEvent(new CustomEvent("cubetrail:ask")));
  expect(screen.getByRole("textbox", { name: "Your request" })).toHaveValue("");
});

it("o primeiro Esc para o ditado, e o segundo fecha", async () => {
  const { user, messages } = openAsk();
  await user.click(await screen.findByRole("button", { name: "Dictate" }));
  await user.keyboard("{Escape}");
  expect(messages).not.toContainEqual({ close: true });
  await user.keyboard("{Escape}");
  expect(messages.at(-1)).toEqual({ close: true });
});

it("não envia para um projeto cuja pasta sumiu, e guarda o texto", async () => {
  const { user, server } = openAsk(new FakeServer().on("GET /api/projects", { projects: [{ id: "p1", current: true, dir: "/projeto", valid: false, git: false }] }));
  await screen.findByText("The folder of projeto was not found");
  await user.type(screen.getByRole("textbox", { name: "Your request" }), "Hi{Enter}");
  expect(screen.getByRole("textbox", { name: "Your request" })).toHaveValue("Hi");
  expect(server.commands).toEqual([]);
});

it("Settings troca as teclas, recusa um modificador só e desliga", async () => {
  const { user } = openAsk();
  await waitFor(() => expect(document.querySelector(".ask")).toBeInTheDocument());
  document.body.innerHTML = "";
  renderApp(new FakeServer().on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] }).on("GET /api/threads", { threads: [] }), "/settings");
  await user.click(await screen.findByRole("button", { name: "Change" }));
  await user.keyboard("{Meta>}c{/Meta}");
  expect(screen.getByText(/^Use two of/)).toBeInTheDocument();
  await user.keyboard("{Control>}{Alt>}a{/Alt}{/Control}");
  expect(await screen.findByText("Control Option A")).toBeInTheDocument();
  await user.click(screen.getByRole("switch", { name: "Ask from any app" }));
  await waitFor(() => expect(screen.queryByRole("button", { name: "Change" })).not.toBeInTheDocument());
});
