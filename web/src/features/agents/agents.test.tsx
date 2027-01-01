import { screen, waitFor, within } from "@testing-library/react";
import { buildAgent, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const github = { id: "gh", name: "GitHub", url: "https://exemplo.test/mcp", trusts_read_only: false, tools: [], agent_ids: ["coder"] };

it("cria o agente com instruções e apps, e abre a conversa dele", async () => {
  const created = buildAgent("pesquisador", "Researcher");
  const server = new FakeServer()
    .on("GET /api/connections", { connections: [github] })
    .on("POST /api/agents", created)
    .on("PUT /api/agents/pesquisador/soul", undefined)
    .on("PUT /api/connections/gh/agents", undefined);
  const user = renderApp(server, "/new-agent");
  await user.click(await screen.findByRole("button", { name: /From scratch/ }));
  await user.type(await screen.findByLabelText("Name"), "Researcher");
  await user.type(screen.getByLabelText("Instructions"), "Show the sources.");
  await user.click(screen.getByRole("checkbox", { name: "GitHub" }));
  await user.click(screen.getByRole("radio", { name: "Violet" }));
  await user.click(screen.getByRole("button", { name: "Create agent" }));

  await waitFor(() => expect(server.requests).toHaveLength(3));
  expect(server.requests[0]).toMatchObject({ route: "POST /api/agents", body: { name: "Researcher", color: "violet", permissions: { run_commands: "ask" } } });
  expect(server.requests[1]).toEqual({ route: "PUT /api/agents/pesquisador/soul", body: { content: "Show the sources." } });
  expect(server.requests[2]).toEqual({ route: "PUT /api/connections/gh/agents", body: { agent_ids: ["coder", "pesquisador"] } });
});

it("continua do mesmo agente quando só as instruções falham", async () => {
  const agent = buildAgent("novo", "New");
  const server = new FakeServer()
    .on("POST /api/agents", agent)
    .on("PATCH /api/agents/novo", agent)
    .on("PUT /api/agents/novo/soul", new FakeError(500, "internal", "could not save"));
  const user = renderApp(server, "/new-agent");
  await user.click(await screen.findByRole("button", { name: /From scratch/ }));
  await user.type(await screen.findByLabelText("Name"), "New");
  await user.type(screen.getByLabelText("Instructions"), "x");
  await user.click(screen.getByRole("button", { name: "Create agent" }));
  expect(await screen.findByText("could not save")).toBeInTheDocument();
  server.on("PUT /api/agents/novo/soul", undefined);
  await user.click(screen.getByRole("button", { name: "Create agent" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/agents", "PUT /api/agents/novo/soul", "PATCH /api/agents/novo", "PUT /api/agents/novo/soul"]));
});

it("mostra o erro no campo e avisa sobre comandos sem aprovação", async () => {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "Be brief." })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("PATCH /api/agents/coder", new FakeError(400, "invalid_field", "enter a name", "name"));
  const user = renderApp(server, "/agents/coder/edit");
  const name = await screen.findByLabelText("Name");
  expect(screen.getByLabelText("Instructions")).toHaveValue("Be brief.");
  await user.click(within(screen.getByRole("group", { name: "Run terminal commands" })).getByRole("radio", { name: "Allow" }));
  expect(screen.getByText(/even outside the project/)).toBeInTheDocument();
  await user.clear(name);
  await user.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByText("enter a name")).toBeInTheDocument();
  expect(name).toHaveAttribute("aria-invalid", "true");
  expect(server.requests[0]?.body).not.toHaveProperty("id");
});

it("apaga só depois de confirmar", async () => {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("DELETE /api/agents/coder", undefined);
  const user = renderApp(server, "/agents/coder/edit");
  await user.click(await screen.findByRole("button", { name: "Delete agent" }));
  expect(server.requests).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Delete" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["DELETE /api/agents/coder"]));
});

it("mostra o que vem no arquivo antes de importar o agente", async () => {
  const file = { cubetrail_agent: 1, name: "Writer", role: "", color: "lime", accessory: "none", max_steps: 8, instructions: "Write short texts.", skills: [{ name: "tone", description: "When writing", steps: "Be kind." }] };
  const server = new FakeServer().on("POST /api/agents/import", buildAgent("writer", "Writer"));
  const user = renderApp(server, "/new-agent");
  await user.click(await screen.findByRole("button", { name: /From scratch/ }));
  const input = await screen.findByLabelText("Agent file");
  await user.upload(input, new File(["{}"], "other.json", { type: "application/json" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("not a CubeTrail agent file");
  await user.upload(input, new File([JSON.stringify(file)], "writer.cubetrail.json", { type: "application/json" }));
  expect(await screen.findByText("Write short texts.")).toBeInTheDocument();
  expect(screen.getByText(/Be kind\./)).toBeInTheDocument();
  expect(server.requests).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Import agent" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/agents/import", body: file }]));
});

it("cria a partir de um modelo e salva as instruções dele", async () => {
  const server = new FakeServer().on("POST /api/agents", buildAgent("novo", "Coder")).on("PUT /api/agents/novo/soul", undefined);
  const user = renderApp(server, "/new-agent");
  await user.click(await screen.findByRole("button", { name: /Writes the code/ }));
  expect(screen.getByLabelText("Name")).toHaveValue("Coder");
  await user.click(screen.getByRole("button", { name: "Create agent" }));
  await waitFor(() => expect(server.requests).toHaveLength(2));
  expect(server.requests[1]).toEqual({ route: "PUT /api/agents/novo/soul", body: { content: "Write code." } });
});

it("liga a permissão total só depois de confirmar", async () => {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("PATCH /api/agents/coder", buildAgent("coder", "Coder"));
  const user = renderApp(server, "/agents/coder/edit");
  const fullAccess = await screen.findByRole("switch", { name: "Full access" });
  expect(fullAccess).not.toBeChecked();

  await user.click(fullAccess);
  const dialog = screen.getByRole("dialog", { name: "Give this agent full access?" });
  expect(dialog).toHaveTextContent("Any file on this computer, including deleting and files with passwords");
  expect(dialog).toHaveTextContent("can trick the agent into deleting your files, sending your passwords");
  expect(within(dialog).getByText("The Stop button")).toBeInTheDocument();
  await user.click(within(dialog).getByRole("button", { name: "Cancel" }));
  expect(fullAccess).not.toBeChecked();
  expect(screen.getByRole("group", { name: "Change files" })).toBeInTheDocument();

  await user.click(fullAccess);
  await user.click(screen.getByRole("button", { name: "Give full access" }));
  expect(fullAccess).toBeChecked();
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(screen.queryByRole("group", { name: "Change files" })).not.toBeInTheDocument();
  expect(screen.getByText(/leave alone with your computer/)).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ route: "PATCH /api/agents/coder", body: { full_access: true } }));
});

it("desliga a permissão total sem perguntar", async () => {
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [{ ...buildAgent("coder", "Coder"), full_access: true }] })
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" });
  const user = renderApp(server, "/agents/coder/edit");
  const fullAccess = await screen.findByRole("switch", { name: "Full access" });
  expect(fullAccess).toBeChecked();
  await user.click(fullAccess);
  expect(fullAccess).not.toBeChecked();
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
});

const TRADEBOT = { cubetrail_agent: 1, name: "Tradebot", role: "Studies the market", color: "teal", accessory: "visor", max_steps: 8, instructions: "Never place orders.", skills: [] };

it("mostra as instruções antes de trazer um agente da comunidade", async () => {
  const server = new FakeServer().on("GET /api/community/agents", { agents: [{ ...TRADEBOT, id: "ana-tradebot", author: "ana" }] }).on("POST /api/agents/import", buildAgent("tradebot", "Tradebot"));
  const user = renderApp(server, "/new-agent");

  await user.click(await screen.findByRole("button", { name: "Community" }));
  await user.click(await screen.findByRole("button", { name: "Add Tradebot to team" }));
  const dialog = within(screen.getByRole("dialog"));
  expect(dialog.getByText("Never place orders.")).toBeInTheDocument();
  expect(dialog.getByText("by ana")).toBeInTheDocument();
  expect(dialog.getByText(/you are responsible for what it does/)).toBeInTheDocument();
  expect(server.requests).toEqual([]);
  await user.click(dialog.getByRole("button", { name: "Add to team" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "POST /api/agents/import", body: TRADEBOT }]));
});

it("avisa de uma possível chave e só abre o GitHub depois da confirmação", async () => {
  const open = vi.spyOn(window, "open").mockReturnValue(null);
  const server = new FakeServer()
    .on("GET /api/agents/coder/share", { agent: TRADEBOT, has_secret: true, submission: { url: "https://github.com/x" } })
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" });
  const user = renderApp(server, "/agents/coder/edit");

  await user.click(await screen.findByRole("button", { name: "Share to community" }));
  expect(await screen.findByText(/looks like a password/)).toBeInTheDocument();
  expect(open).not.toHaveBeenCalled();
  await user.click(screen.getByRole("button", { name: "Continue on GitHub" }));
  await waitFor(() => expect(open).toHaveBeenCalledWith("https://github.com/x", "_blank", "noopener"));
  open.mockRestore();
});
