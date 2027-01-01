import { screen, waitFor, within } from "@testing-library/react";
import type { Connection } from "../../domain/connection";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";
const notion: Connection = { id: "n1", name: "Notion", url: "https://notion.test/mcp", trusts_read_only: true, tools: [{ name: "search", description: "Search", read_only: true }], agent_ids: [] };
const catalog = {
  apps: [
    { name: "Notion", url: notion.url, access: ["login"], docs: "https://notion.test" },
    {
      name: "GitHub",
      url: "https://github.test/mcp",
      access: ["code", "token"],
      content_url: "https://github.test/install",
      docs: "https://github.test",
    },
    {
      name: "Hugging Face",
      url: "https://hf.test/mcp",
      access: ["token"],
      note: "Paste a token.",
      steps: [{ text: "Create a token.", url: "https://hf.test/new" }],
      docs: "https://hf.test",
    },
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
  await user.click(await screen.findByRole("button", { name: "Connect Notion" }));
  expect(await screen.findByText("Finish sign-in in your browser.")).toBeInTheDocument();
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
  expect(await screen.findByRole("button", { name: "Manage Notion" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Connect Notion" })).not.toBeInTheDocument();
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

it("mostra a recusa do token no próprio campo", async () => {
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections/login", { in_progress: false })
    .on("POST /api/connections", new FakeError(400, "invalid_field", "token refused", "token"));
  const user = renderApp(server, "/plugins");
  await user.click(
    await screen.findByRole("button", {
      name: "See the steps for Hugging Face",
    }),
  );
  expect(screen.getByRole("link", { name: "Open the page of step 1" })).toHaveAttribute("href", "https://hf.test/new");
  await user.type(screen.getByLabelText("Token"), "errado");
  await user.click(screen.getByRole("button", { name: "Connect" }));
  expect(await screen.findByText("token refused")).toBeInTheDocument();
  expect(screen.getAllByText("token refused")).toHaveLength(1);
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
  await user.click(await screen.findByRole("button", { name: "Manage Notion" }));
  await user.click(screen.getByRole("button", { name: "Disconnect" }));
  await user.click(screen.getByRole("button", { name: "Disconnect" }));
  expect(await screen.findByText(/the app did not confirm/)).toBeInTheDocument();
});

it("só roda um app deste computador depois que a pessoa revisa o comando", async () => {
  const local = { id: "l1", name: "Files", url: "", command: "npx -y files-server", trusts_read_only: false, tools: [], agent_ids: [] };
  const server = new FakeServer().on("GET /api/connections", { connections: [] }).on("POST /api/connections/local", local);
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Add an app on this computer" }));
  await user.type(screen.getByLabelText("Name"), "Files");
  await user.type(screen.getByLabelText("Command"), "npx -y files-server");
  await user.type(screen.getByLabelText("Variables"), "KEY=1");
  await user.click(screen.getByRole("button", { name: "Review" }));
  expect(screen.getByRole("dialog", { name: "Run Files on this computer?" })).toHaveTextContent("npx -y files-server");
  expect(server.requests).toEqual([]);
  server.on("GET /api/connections", { connections: [local] });
  await user.click(screen.getByRole("button", { name: "Run and connect" }));
  await waitFor(() =>
    expect(server.requests).toEqual([
      { route: "POST /api/connections/local", body: { name: "Files", command: "npx -y files-server", variables: "KEY=1", trusts_read_only: false, confirmed: true } },
    ]),
  );
  expect(await screen.findByRole("dialog", { name: "Files" })).toHaveTextContent("npx -y files-server");
  expect(screen.queryByRole("button", { name: "Sign in again" })).not.toBeInTheDocument();
});

it("sem apps conectados, leva à lista de apps e some ao pesquisar", async () => {
  Element.prototype.scrollIntoView ??= () => {};
  const server = new FakeServer().on("GET /api/connections/catalog", catalog).on("GET /api/connections", { connections: [] });
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Connect an app" }));
  expect(screen.getByRole("heading", { name: "Connect in one click" })).toHaveFocus();
  await user.type(screen.getByRole("searchbox", { name: "Search apps" }), "git");
  expect(screen.queryByRole("heading", { name: "No apps connected" })).not.toBeInTheDocument();
});

it("mostra o código do GitHub, copia ao abrir o site e permite desistir", async () => {
  let isWaiting = false;
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections", { connections: [] })
    .on("GET /api/connections/login", () =>
      isWaiting
        ? {
            in_progress: true,
            name: "GitHub",
            code: { text: "WDJB-MJHT", url: "https://github.test/device" },
          }
        : { in_progress: false },
    )
    .on("POST /api/connections/login", () => {
      isWaiting = true;
    })
    .on("POST /api/connections/login/cancel", () => {
      isWaiting = false;
    });
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Connect GitHub" }));
  const dialog = await screen.findByRole("dialog", { name: "Connect GitHub" }, { timeout: 3000 });
  expect(dialog).toHaveTextContent("WDJB-MJHT");
  const link = within(dialog).getByRole("link", {
    name: "Copy code and open GitHub",
  });
  expect(link).toHaveAttribute("href", "https://github.test/device");
  await user.click(link);
  expect(await navigator.clipboard.readText()).toBe("WDJB-MJHT");
  expect(within(dialog).getByRole("status")).toHaveTextContent("Waiting for GitHub");
  await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
});

it("em Manage, libera a leitura sem aprovação e leva à escolha dos repositórios", async () => {
  const github: Connection = {
    ...notion,
    id: "g1",
    name: "GitHub",
    url: "https://github.test/mcp",
    trusts_read_only: false,
  };
  const server = new FakeServer()
    .on("GET /api/connections/catalog", catalog)
    .on("GET /api/connections", { connections: [github] })
    .on("GET /api/connections/login", { in_progress: false })
    .on("PUT /api/connections/g1/trust", { ...github, trusts_read_only: true });
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("button", { name: "Manage GitHub" }));
  expect(screen.getByRole("link", { name: "Choose repositories" })).toHaveAttribute("href", "https://github.test/install");
  await user.click(screen.getByRole("switch", { name: "Read without asking for approval" }));
  await waitFor(() =>
    expect(server.requests.at(-1)).toEqual({
      route: "PUT /api/connections/g1/trust",
      body: { trusts_read_only: true },
    }),
  );
});
