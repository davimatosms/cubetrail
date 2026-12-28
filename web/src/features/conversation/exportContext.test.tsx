import { screen, waitFor } from "@testing-library/react";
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
  expect(server.requests.at(-1)).toEqual({ route: SAVE, body: { content: "# Handoff edited", replace: false } });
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
  expect(server.requests.at(-1)?.body).toEqual({ content: "# Handoff edited", replace: true });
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
