import { act, screen } from "@testing-library/react";
import { buildAgent, buildMessage, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
import type { DictationMessage } from "./useDictation";

/** Abre a conversa no app do Mac. `tell` fala pelo ditado mais recente. */
async function openOnMac() {
  const messages: DictationMessage[] = [];
  vi.stubGlobal("webkit", { messageHandlers: { dictation: { postMessage: (message: DictationMessage) => messages.push(message) } } });
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ content: "Hi" })], has_more: false });
  const user = renderApp(server, "/agents/coder");
  const input = await screen.findByRole<HTMLTextAreaElement>("textbox", { name: "Message Coder" });
  const lastId = () => messages.flatMap((message) => ("start" in message ? [message.start] : [])).at(-1);
  const tell = (news: object, id = lastId()) => act(() => window.dispatchEvent(new CustomEvent("cubetrail:dictation", { detail: { id, ...news } })));
  const dictate = () => user.click(screen.getByRole("button", { name: "Dictate" }));
  return { user, messages, input, tell, dictate, lastId };
}

afterEach(() => vi.unstubAllGlobals());

it("fora do app do Mac, não mostra o microfone", async () => {
  renderApp(new FakeServer().on("GET /api/agents", { agents: [buildAgent("coder", "Coder")] }).on("GET /api/threads", { threads: [] }), "/agents/coder");
  await screen.findByRole("textbox", { name: "Message Coder" });
  expect(screen.queryByRole("button", { name: "Dictate" })).not.toBeInTheDocument();
});

it("escreve a fala onde está o cursor, sem enviar", async () => {
  const { user, messages, input, tell, dictate } = await openOnMac();
  await user.type(input, "Please now");
  input.setSelectionRange(6, 7); // O espaço entre as palavras.
  await dictate();
  tell({ state: "starting", language: "pt-BR" });
  tell({ state: "listening" });
  expect(screen.getByText(/^Listening in/)).toHaveTextContent("Listening in Portuguese");
  tell({ text: "check" });
  tell({ text: "check the tests" });
  expect(input).toHaveValue("Please check the tests now");
  expect(input.selectionStart).toBe("Please check the tests ".length);
  await user.keyboard("{Escape}");
  expect(messages.at(-1)).toEqual({ finish: true });
  tell({ text: "Check the tests." }); // A correção final chega depois de parar.
  tell({ state: "idle" });
  expect(input).toHaveValue("Please Check the tests. now");
  expect(input).toHaveFocus();
});

it("trocar de idioma guarda o que já foi dito", async () => {
  const { user, messages, input, tell, dictate, lastId } = await openOnMac();
  await dictate();
  const first = lastId();
  tell({ state: "listening", language: "en-US" });
  tell({ text: "Hello." });
  await user.click(screen.getByRole("button", { name: "Dictation language: English" }));
  await user.click(screen.getByRole("menuitem", { name: "Portuguese (Brazil)" }));
  expect(messages.at(-1)).toEqual({ start: lastId(), language: "pt-BR" });
  tell({ text: "Late" }, first); // Do ditado anterior.
  tell({ text: "Tudo bem?" });
  expect(input).toHaveValue("Hello. Tudo bem?");
});

it("digitar assume o texto, e a fala atrasada não entra", async () => {
  const { user, messages, input, tell, dictate } = await openOnMac();
  await dictate();
  tell({ state: "listening" });
  tell({ text: "Hello" });
  await user.type(input, "!");
  expect(messages.at(-1)).toEqual({ cancel: true });
  tell({ text: "Hello again" });
  expect(input).toHaveValue("Hello!");
  expect(screen.getByRole("button", { name: "Dictate" })).toBeInTheDocument();
});

it("explica cada problema e oferece a saída", async () => {
  const { user, messages, tell, dictate, lastId } = await openOnMac();
  await dictate();
  tell({ problem: "denied" });
  tell({ state: "idle" });
  expect(screen.getByRole("alert")).toHaveTextContent("CubeTrail can't use the microphone.");
  await user.click(screen.getByRole("button", { name: "Open System Settings" }));
  expect(messages.at(-1)).toEqual({ settings: true });
  await dictate();
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  tell({ language: "pt-BR", problem: "unsupported", state: "idle" });
  await user.click(screen.getByRole("button", { name: "Use English" }));
  expect(messages.at(-1)).toEqual({ start: lastId(), language: "en-US" });
});
