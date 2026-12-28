import { fireEvent, screen, waitFor } from "@testing-library/react";
import { buildThread, FakeError, FakeServer } from "../test/fakeServer";
import { renderApp } from "../test/renderApp";

const DOWNLOAD = "POST /api/version/download";
const INSTALL = "POST /api/version/install";

function atStage(stage: string, server = new FakeServer()) {
  const newer = { version: "0.2.0", url: "https://cubetrail.vercel.app/", can_install: true };
  return server.on("GET /api/version", { version: "0.1.0", newer, update: { stage, done: 9_000_000, total: 20_000_000 } });
}

/** O download começa assim que o servidor recebe o pedido. */
function readyToDownload() {
  const server = atStage("");
  return server.on(DOWNLOAD, () => void atStage("downloading", server));
}

const findUpdate = () => screen.findByRole("button", { name: "New version Update to 0.2.0" });
const findProgress = () => screen.findByRole("group", { name: "Downloading 0.2.0" });
const findRestart = () => screen.findByRole("button", { name: "Restart to update 0.2.0 is ready" });
const findFailure = () => screen.findByRole("link", { name: "Update failed Download from the site" });

async function downloadWithEnter(server: FakeServer) {
  const user = renderApp(server, "/agents/coder");
  (await findUpdate()).focus();
  await user.keyboard("{Enter}");
  return user;
}

it("leva o foco do botão ao progresso e depois ao botão de reiniciar", async () => {
  const server = readyToDownload();
  await downloadWithEnter(server);
  expect(await findProgress()).toHaveFocus();
  atStage("ready", server);
  expect(await findRestart()).toHaveFocus();
});

it("leva o foco ao link quando o download falha no meio", async () => {
  const server = readyToDownload();
  await downloadWithEnter(server);
  expect(await findProgress()).toHaveFocus();
  atStage("failed", server);
  expect(await findFailure()).toHaveFocus();
});

it("leva o foco ao link quando o download nem começa", async () => {
  await downloadWithEnter(atStage("").on(DOWNLOAD, new FakeError(500, "internal", "no")));
  expect(await findFailure()).toHaveFocus();
});

it("não tira o foco de onde a pessoa já está", async () => {
  const server = readyToDownload();
  await downloadWithEnter(server);
  await findProgress();
  const elsewhere = screen.getByRole("link", { name: "Activity" });
  elsewhere.focus();
  atStage("ready", server);
  await findRestart();
  expect(elsewhere).toHaveFocus();
});

it("faz um só pedido de download com cliques repetidos", async () => {
  const server = readyToDownload();
  renderApp(server, "/agents/coder");
  const button = await findUpdate();
  fireEvent.click(button);
  fireEvent.click(button);
  await findProgress();
  expect(server.requests.map(({ route }) => route)).toEqual([DOWNLOAD]);
});

it("mantém o foco e faz um só pedido ao reiniciar com cliques repetidos", async () => {
  const server = atStage("ready");
  server.on(INSTALL, () => void atStage("restarting", server));
  renderApp(server, "/agents/coder");
  const button = await findRestart();
  button.focus();
  fireEvent.click(button);
  fireEvent.click(button);
  await waitFor(() => expect(button).toHaveAttribute("aria-disabled", "true"));
  fireEvent.click(button);
  expect(button).toHaveFocus();
  expect(button).toBeEnabled();
  expect(server.requests).toEqual([{ route: INSTALL, body: { now: false } }]);
});

it("deixa tentar de novo quando o pedido de reiniciar falha", async () => {
  const server = atStage("ready").on(INSTALL, new FakeError(500, "internal", "no"));
  const user = renderApp(server, "/agents/coder");
  await user.click(await findRestart());
  await screen.findByRole("alert");
  await user.click(await findRestart());
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual([INSTALL, INSTALL]));
});

it.each([
  ["Restart now", true],
  ["Restart when done", false],
])("faz um só pedido em %s e fecha o diálogo", async (name, now) => {
  const server = atStage("ready").on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy: true })] });
  server.on(INSTALL, () => void atStage(now ? "restarting" : "waiting", server));
  const user = renderApp(server, "/agents/coder");
  const card = await findRestart();
  await user.click(card);
  const confirm = await screen.findByRole("button", { name });
  fireEvent.click(confirm);
  fireEvent.click(confirm);
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  // O navegador devolve o foco ao cartão, mas só se ele puder recebê-lo.
  expect(card).toBeEnabled();
  expect(server.requests).toEqual([{ route: INSTALL, body: { now } }]);
});
