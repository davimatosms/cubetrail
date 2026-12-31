import { fireEvent, screen, waitFor } from "@testing-library/react";
import { isPhone } from "../../domain/phone";
import { buildMessage, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

vi.mock("../../domain/phone", async (original) => ({ ...(await original<typeof import("../../domain/phone")>()), isPhone: vi.fn(() => false) }));

const WRITE = "POST /api/threads/t1/handoff";
const SAVE = "PUT /api/project/handoff";

function serverWithHandoff(hiddenKeys = 0) {
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", { messages: [buildMessage({ role: "user", content: "Hi" })], has_more: false })
    .on(WRITE, { content: "# Handoff", hidden_keys: hiddenKeys })
    .on(SAVE, undefined);
}

async function openMenu(server: FakeServer) {
  const user = renderApp(server, "/agents/coder");
  await screen.findByText("Hi");
  await user.click(screen.getByRole("button", { name: "Conversations" }));
  return user;
}

async function openExport(server: FakeServer) {
  const user = await openMenu(server);
  await user.click(screen.getByRole("menuitem", { name: "Export context" }));
  return user;
}

const field = () => screen.findByRole("textbox", { name: "HANDOFF.md" });

it("só escreve quando a pessoa pede e salva o texto que ela editou", async () => {
  const server = serverWithHandoff();
  const user = await openExport(server);
  expect(server.requests).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Write it" }));
  expect(await field()).toHaveFocus();
  expect(await field()).toHaveAccessibleDescription("Read it before you save. Remove anything private.");
  expect(server.requests).toEqual([{ route: WRITE, body: undefined }]);
  await user.type(await field(), " edited");
  await user.click(await screen.findByRole("button", { name: "Save to project" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(server.requests.at(-1)).toEqual({ route: SAVE, body: { thread_id: "t1", content: "# Handoff edited", replace: false } });
});

it("pergunta antes de substituir e guarda a edição ao voltar", async () => {
  const server = serverWithHandoff().on(SAVE, (body: unknown) =>
    (body as { replace: boolean }).replace ? undefined : new FakeError(409, "file_exists", "the project already has this file"),
  );
  const user = await openExport(server);
  await user.click(screen.getByRole("button", { name: "Write it" }));
  await user.type(await field(), " edited");
  await user.click(await screen.findByRole("button", { name: "Save to project" }));
  expect(await screen.findByRole("dialog", { name: "Replace HANDOFF.md?" })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Back" })).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Back" }));
  expect(await field()).toHaveValue("# Handoff edited");
  expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Save to project" }));
  await user.click(await screen.findByRole("button", { name: "Replace" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  expect(server.requests.at(-1)?.body).toEqual({ thread_id: "t1", content: "# Handoff edited", replace: true });
});

it("mostra a falha ao salvar sem perder a edição", async () => {
  const server = serverWithHandoff().on(SAVE, new FakeError(500, "internal", "could not save"));
  const user = await openExport(server);
  await user.click(screen.getByRole("button", { name: "Write it" }));
  await user.type(await field(), " edited");
  await user.click(await screen.findByRole("button", { name: "Save to project" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("could not save");
  expect(await field()).toHaveValue("# Handoff edited");
});

it("interrompe a escrita ao cancelar", async () => {
  const user = await openExport(serverWithHandoff());
  const answer = fetch;
  let signal: AbortSignal | null | undefined;
  vi.stubGlobal("fetch", (path: string, init: RequestInit = {}) => {
    if (!path.endsWith("/handoff")) return answer(path, init);
    signal = init.signal;
    return new Promise(() => {});
  });
  await user.click(screen.getByRole("button", { name: "Write it" }));
  expect(await screen.findByText("Writing HANDOFF.md…")).toHaveAttribute("role", "status");
  expect(signal?.aborted).toBe(false);
  await user.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(signal?.aborted).toBe(true);
});

it("deixa tentar de novo quando a escrita falha", async () => {
  const server = serverWithHandoff().on(WRITE, new FakeError(500, "internal", "internal error"));
  const user = await openExport(server);
  await user.click(screen.getByRole("button", { name: "Write it" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Could not write the text. Nothing was saved.");
  server.on(WRITE, { content: "# Second", hidden_keys: 0 });
  await user.click(screen.getByRole("button", { name: "Try again" }));
  expect(await field()).toHaveValue("# Second");
});

it.each([
  [1, "1 possible key was hidden."],
  [2, "2 possible keys were hidden."],
])("avisa que escondeu %i chave(s)", async (count, text) => {
  const user = await openExport(serverWithHandoff(count));
  await user.click(screen.getByRole("button", { name: "Write it" }));
  expect(await field()).toHaveAccessibleDescription(`${text} Others may remain, so read the text.`);
});

it("sem projeto, só baixa, e baixa o texto editado", async () => {
  const files: Blob[] = [];
  vi.stubGlobal("URL", Object.assign(URL, { createObjectURL: (file: Blob) => (files.push(file), "blob:x"), revokeObjectURL: () => {} }));
  const names: string[] = [];
  const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(function (this: HTMLAnchorElement) {
    names.push(this.download);
  });
  const user = await openExport(serverWithHandoff().on("GET /api/settings", { project_dir: "" }));
  await user.click(screen.getByRole("button", { name: "Write it" }));
  await user.type(await field(), " edited");
  expect(screen.queryByRole("button", { name: "Save to project" })).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Download" }));
  expect(names).toEqual(["HANDOFF.md"]);
  expect(files[0]?.size).toBe("# Handoff edited".length);
  click.mockRestore();
});

it("não aparece no celular", async () => {
  vi.mocked(isPhone).mockReturnValue(true);
  await openMenu(serverWithHandoff());
  expect(screen.queryByRole("menuitem", { name: "Export context" })).not.toBeInTheDocument();
  vi.mocked(isPhone).mockReturnValue(false);
});

/** Esc: o navegador avisa o diálogo com o evento "cancel". */
const pressEscape = () => fireEvent(screen.getByRole("dialog"), new Event("cancel", { cancelable: true }));
const pressClose = () => fireEvent.click(screen.getByRole("button", { name: "Close" }));

async function writeAndEdit(server: FakeServer) {
  const user = await openExport(server);
  await user.click(screen.getByRole("button", { name: "Write it" }));
  await user.type(await field(), " edited");
  return user;
}

describe("ao fechar", () => {
  it.each([
    ["Esc", pressEscape],
    ["o botão de fechar", pressClose],
  ])("com %s, pergunta antes de perder o texto", async (_, close) => {
    const user = await writeAndEdit(serverWithHandoff());
    close();
    expect(screen.getByRole("dialog", { name: "Discard this text?" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Keep it" })).toHaveFocus();
    close();
    expect(await field()).toHaveValue("# Handoff edited");
    expect(await field()).toHaveFocus();
    close();
    await user.click(screen.getByRole("button", { name: "Keep it" }));
    expect(await field()).toHaveValue("# Handoff edited");
    close();
    await user.click(screen.getByRole("button", { name: "Discard" }));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("não pergunta depois de baixar, só se o texto mudou de novo", async () => {
    vi.stubGlobal("URL", Object.assign(URL, { createObjectURL: () => "blob:x", revokeObjectURL: () => {} }));
    const click = vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
    const user = await writeAndEdit(serverWithHandoff());
    await user.click(screen.getByRole("button", { name: "Download" }));
    await user.type(await field(), " again");
    pressEscape();
    await user.click(screen.getByRole("button", { name: "Keep it" }));
    await user.click(screen.getByRole("button", { name: "Download" }));
    pressEscape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    click.mockRestore();
  });

  it("na pergunta de substituir, só volta ao texto", async () => {
    const user = await writeAndEdit(serverWithHandoff().on(SAVE, new FakeError(409, "file_exists", "the project already has this file")));
    await user.click(await screen.findByRole("button", { name: "Save to project" }));
    await screen.findByRole("dialog", { name: "Replace HANDOFF.md?" });
    pressEscape();
    expect(await field()).toHaveValue("# Handoff edited");
    expect(screen.getByRole("dialog", { name: "Export context" })).toBeInTheDocument();
  });

  it("durante o salvamento, guarda o texto se ele falhar", async () => {
    const user = await writeAndEdit(serverWithHandoff());
    const answer = fetch;
    let fail: (error: Error) => void = () => {};
    vi.stubGlobal("fetch", (path: string, init: RequestInit = {}) =>
      path.endsWith("/handoff") ? new Promise((_, reject) => (fail = reject)) : answer(path, init),
    );
    await user.click(await screen.findByRole("button", { name: "Save to project" }));
    expect(await field()).toHaveAttribute("readonly");
    pressEscape();
    expect(screen.getByRole("dialog", { name: "Discard this text?" })).toBeInTheDocument();
    fail(new TypeError("Failed to fetch"));
    await user.click(screen.getByRole("button", { name: "Keep it" }));
    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(await field()).toHaveValue("# Handoff edited");
    expect(await field()).not.toHaveAttribute("readonly");
  });

  it("fecha direto antes de escrever, depois de uma falha e com o texto apagado", async () => {
    const server = serverWithHandoff().on(WRITE, new FakeError(500, "internal", "internal error"));
    const user = await openExport(server);
    pressEscape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    async function reopen() {
      await user.click(screen.getByRole("button", { name: "Conversations" }));
      await user.click(screen.getByRole("menuitem", { name: "Export context" }));
      await user.click(screen.getByRole("button", { name: "Write it" }));
    }
    await reopen();
    await screen.findByRole("alert");
    pressEscape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();

    server.on(WRITE, { content: "# Handoff", hidden_keys: 0 });
    await reopen();
    await user.clear(await field());
    pressEscape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("fecha direto enquanto escreve", async () => {
    const user = await openExport(serverWithHandoff());
    const answer = fetch;
    vi.stubGlobal("fetch", (path: string, init: RequestInit = {}) => (path.endsWith("/handoff") ? new Promise(() => {}) : answer(path, init)));
    await user.click(screen.getByRole("button", { name: "Write it" }));
    await screen.findByText("Writing HANDOFF.md…");
    pressEscape();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });
});

it("com a tecla Esc repetida, o navegador não fecha a janela sozinho", async () => {
  await writeAndEdit(serverWithHandoff());
  for (const title of ["Discard this text?", "Export context", "Discard this text?"]) {
    // Falso quando o navegador foi impedido de agir.
    expect(fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" })).toBe(false);
    expect(screen.getByRole("dialog", { name: title })).toBeInTheDocument();
  }
  fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape", repeat: true });
  expect(screen.getByRole("dialog", { name: "Discard this text?" })).toBeInTheDocument();
});

it("se o navegador fecha a janela mesmo assim, ela volta com o texto", async () => {
  await writeAndEdit(serverWithHandoff());
  const dialog = screen.getByRole<HTMLDialogElement>("dialog");
  dialog.close();
  fireEvent(dialog, new Event("close"));
  expect(dialog.open).toBe(true);
  expect(await field()).toHaveValue("# Handoff edited");
});
