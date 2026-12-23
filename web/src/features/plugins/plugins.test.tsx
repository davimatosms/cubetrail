import { screen, waitFor, within } from "@testing-library/react";
import type { Connection } from "../../domain/connection";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const notion: Connection = { id: "n1", name: "Notion", url: "https://notion.test/mcp", trusts_read_only: true, tools: [{ name: "search", description: "Busca", read_only: true }], agent_ids: [] };
const catalog = {
  apps: [
    { name: "Notion", url: notion.url, access: ["login"], docs: "https://notion.test" },
    { name: "GitHub", url: "https://github.test/mcp", access: ["token", "own_client"], note: "Cole um token.", docs: "https://github.test" },
  ],
};

it("conecta pelo navegador e abre a escolha dos agentes ao terminar", async () => {
  let isDone = false;
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections", () => ({ connections: isDone ? [notion] : [] }))
    .on("GET /api/connections/login", () => (isDone ? { in_progress: false, connection_id: "n1" } : { in_progress: false }))
    .on("POST /api/connections/login", undefined)
    .on("PUT /api/connections/n1/agents", notion);
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Conectar Notion" }));
  await user.click(screen.getByRole("button", { name: "Continuar no navegador" }));
  expect(await screen.findByText("Termine o login no navegador.")).toBeInTheDocument();
  isDone = true;
  const dialog = await screen.findByRole("dialog", { name: "Notion" }, { timeout: 3000 });
  await user.click(within(dialog).getByRole("switch", { name: "Coder" }));
  await waitFor(() => expect(server.requests.at(-1)).toEqual({ route: "PUT /api/connections/n1/agents", body: { agent_ids: ["coder"] } }));
});

it("não mostra o resultado de um login antigo", async () => {
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections", { connections: [notion] })
    .on("GET /api/connections/login", { in_progress: false, connection_id: "n1" });
  renderApp(server, "/plugins");
  expect(await screen.findByRole("button", { name: "Gerenciar Notion" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Conectar Notion" })).not.toBeInTheDocument();
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

it("mostra a recusa do token no próprio campo", async () => {
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections/login", { in_progress: false })
    .on("POST /api/connections", new FakeError(400, "invalid_field", "token recusado", "token"));
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Conectar GitHub" }));
  await user.type(screen.getByLabelText("Token"), "errado");
  await user.click(screen.getByRole("button", { name: "Conectar" }));
  expect(await screen.findByText("token recusado")).toBeInTheDocument();
  expect(screen.getAllByText("token recusado")).toHaveLength(1);
  expect(screen.getByLabelText("Token")).toHaveAttribute("aria-invalid", "true");
});

it("avisa quando o app não confirma o fim do acesso", async () => {
  let isConnected = true;
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections", () => ({ connections: isConnected ? [notion] : [] }))
    .on("GET /api/connections/login", { in_progress: false })
    .on("DELETE /api/connections/n1", () => {
      isConnected = false;
      return { revoked: false };
    });
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Gerenciar Notion" }));
  await user.click(screen.getByRole("button", { name: "Desconectar" }));
  await user.click(screen.getByRole("button", { name: "Desconectar" }));
  expect(await screen.findByText(/o app não confirmou/)).toBeInTheDocument();
});
