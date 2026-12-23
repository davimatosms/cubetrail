import { screen, waitFor, within } from "@testing-library/react";
import { buildAgent, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const github = { id: "gh", name: "GitHub", url: "https://exemplo.test/mcp", trusts_read_only: false, tools: [], agent_ids: ["coder"] };

it("cria o agente com instruções e apps, e abre a conversa dele", async () => {
  const created = buildAgent("pesquisador", "Pesquisador");
  const server = new FakeServer()
    .on("GET /api/connections", { connections: [github] })
    .on("POST /api/agents", created)
    .on("PUT /api/agents/pesquisador/soul", undefined)
    .on("PUT /api/connections/gh/agents", undefined);
  const user = renderApp(server, "/novo-agente");
  await user.type(await screen.findByLabelText("Nome"), "Pesquisador");
  await user.type(screen.getByLabelText("Instruções"), "Mostre as fontes.");
  await user.click(screen.getByRole("checkbox", { name: "GitHub" }));
  await user.click(screen.getByRole("radio", { name: "Violeta" }));
  await user.click(screen.getByRole("button", { name: "Criar agente" }));

  await waitFor(() => expect(server.requests).toHaveLength(3));
  expect(server.requests[0]).toMatchObject({ route: "POST /api/agents", body: { name: "Pesquisador", color: "violet", permissions: { run_commands: "ask" } } });
  expect(server.requests[1]).toEqual({ route: "PUT /api/agents/pesquisador/soul", body: { content: "Mostre as fontes." } });
  expect(server.requests[2]).toEqual({ route: "PUT /api/connections/gh/agents", body: { agent_ids: ["coder", "pesquisador"] } });
});

it("continua do mesmo agente quando só as instruções falham", async () => {
  const agent = buildAgent("novo", "Novo");
  const server = new FakeServer()
    .on("POST /api/agents", agent)
    .on("PATCH /api/agents/novo", agent)
    .on("PUT /api/agents/novo/soul", new FakeError(500, "internal", "não deu para gravar"));
  const user = renderApp(server, "/novo-agente");
  await user.type(await screen.findByLabelText("Nome"), "Novo");
  await user.type(screen.getByLabelText("Instruções"), "x");
  await user.click(screen.getByRole("button", { name: "Criar agente" }));
  expect(await screen.findByText("não deu para gravar")).toBeInTheDocument();
  server.on("PUT /api/agents/novo/soul", undefined);
  await user.click(screen.getByRole("button", { name: "Criar agente" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/agents", "PUT /api/agents/novo/soul", "PATCH /api/agents/novo", "PUT /api/agents/novo/soul"]));
});

it("mostra o erro no campo e avisa sobre comandos sem aprovação", async () => {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "Seja breve." })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("PATCH /api/agents/coder", new FakeError(400, "invalid_field", "informe um nome", "name"));
  const user = renderApp(server, "/agentes/coder/editar");
  const name = await screen.findByLabelText("Nome");
  expect(screen.getByLabelText("Instruções")).toHaveValue("Seja breve.");
  await user.click(within(screen.getByRole("group", { name: "Rodar comandos no terminal" })).getByRole("radio", { name: "Permitir" }));
  expect(screen.getByText(/mesmo fora do projeto/)).toBeInTheDocument();
  await user.clear(name);
  await user.click(screen.getByRole("button", { name: "Salvar" }));
  expect(await screen.findByText("informe um nome")).toBeInTheDocument();
  expect(name).toHaveAttribute("aria-invalid", "true");
  expect(server.requests[0]?.body).not.toHaveProperty("id");
});

it("apaga só depois de confirmar", async () => {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("DELETE /api/agents/coder", undefined);
  const user = renderApp(server, "/agentes/coder/editar");
  await user.click(await screen.findByRole("button", { name: "Apagar agente" }));
  expect(server.requests).toEqual([]);
  await user.click(screen.getByRole("button", { name: "Apagar" }));
  await waitFor(() => expect(server.requests.map(({ route }) => route)).toEqual(["DELETE /api/agents/coder"]));
});
