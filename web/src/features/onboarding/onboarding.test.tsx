import { cleanup, screen, waitFor } from "@testing-library/react";
import { buildAgent, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const project = { dir: "/projeto", valid: true, git: true, branch: "main" };

it("leva quem é novo da pasta até a conversa com a equipe escolhida", async () => {
  let done = false;
  const server = new FakeServer()
    .on("GET /api/agents", () => ({ agents: done ? [buildAgent("a1", "Architect", { slug: "architect" }), buildAgent("a2", "Coder", { slug: "coder" })] : [] }))
    .on("GET /api/onboarding", () => ({ done, project, ready_providers: ["claude-code"], missing: [] }))
    .on("POST /api/onboarding/complete", () => {
      done = true;
      return { onboarding_done: true, agent_ids: ["a1", "a2"] };
    });
  const user = renderApp(server, "/activity");
  expect(await screen.findByRole("heading", { name: "Welcome to CubeTrail" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(screen.getByRole("heading", { name: "Connect your AI" })).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(screen.getByRole("heading", { name: "Meet your team" })).toHaveFocus();
  expect(await screen.findByRole("button", { name: /^Personal agent/ })).toHaveAttribute("aria-pressed", "false");
  await user.click(screen.getByRole("button", { name: /^DevOps/ }));
  await user.click(screen.getByRole("button", { name: /^Reviewer/ }));
  await user.click(screen.getByRole("button", { name: "Start with 2 agents" }));
  expect(await screen.findByRole("heading", { level: 1, name: "Your team is here" })).toBeInTheDocument();
  expect(server.requests).toEqual([{ route: "POST /api/onboarding/complete", body: { templates: ["architect", "coder"] } }]);

  await user.click(screen.getByRole("button", { name: /^Explain this project/ }));
  expect(screen.getByLabelText("Message Architect")).toHaveValue("Explain what this project does and how it is organized. Only read the files, do not change anything.");
  expect(server.requests).toHaveLength(1);
});

it("guarda a equipe ao voltar e não deixa ficar sem ninguém", async () => {
  const server = new FakeServer().on("GET /api/onboarding", { done: false, project, ready_providers: ["claude-code"], missing: [] });
  const user = renderApp(server, "/welcome");
  const goOn = async () => user.click(await screen.findByRole("button", { name: "Continue" }));
  await goOn();
  await goOn();
  for (const name of [/^Architect/, /^Coder/, /^Reviewer/]) await user.click(await screen.findByRole("button", { name }));
  expect(screen.getByRole("button", { name: "Start with 1 agent" })).toBeEnabled();
  await user.click(screen.getByRole("button", { name: "Back" }));
  await goOn();
  expect(await screen.findByRole("button", { name: "Start with 1 agent" })).toBeEnabled();
  await user.click(screen.getByRole("button", { name: /^DevOps/ }));
  expect(screen.getByRole("button", { name: "Choose at least one" })).toBeDisabled();
});

it("deixa chaves e modelos locais em Other options, já abertas para quem as usa", async () => {
  let ready = ["claude-code"];
  const server = new FakeServer().on("GET /api/onboarding", () => ({ done: false, project, ready_providers: ready, missing: [] }));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Continue" }));
  expect(screen.queryByText("API keys")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Other options" }));
  expect(screen.getByText("API keys")).toBeInTheDocument();
  cleanup();
  ready = ["ollama"];
  const other = renderApp(server, "/welcome");
  await other.click(await screen.findByRole("button", { name: "Continue" }));
  expect(screen.getByText("API keys")).toBeInTheDocument();
});

it("mantém o foco no botão enquanto a janela de escolher a pasta está aberta", async () => {
  let closeChooser = () => {};
  const server = new FakeServer()
    .on("GET /api/onboarding", { done: false, project: { dir: "", valid: false, git: false }, ready_providers: [], missing: ["project", "ai"] })
    .on("POST /api/onboarding/choose-folder", () => new Promise((resolve) => (closeChooser = () => resolve({ dir: "", valid: false, git: false }))));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Choose folder" }));
  const waiting = await screen.findByRole("button", { name: "Choose in the window" });
  expect(waiting).toHaveFocus();
  expect(waiting).toBeEnabled();
  await user.click(waiting);
  expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/onboarding/choose-folder"]);
  closeChooser();
  expect(await screen.findByRole("button", { name: "Choose folder" })).toHaveFocus();
});

it("tira o erro da janela quando a pessoa passa a digitar o caminho", async () => {
  const server = new FakeServer()
    .on("GET /api/onboarding", { done: false, project: { dir: "", valid: false, git: false }, ready_providers: [], missing: ["project", "ai"] })
    .on("POST /api/onboarding/choose-folder", new FakeError(500, "internal", "the folder window failed"));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Choose folder" }));
  expect(await screen.findByText("the folder window failed")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Type the path" }));
  expect(screen.queryByText("the folder window failed")).not.toBeInTheDocument();
});

it("não avança sem pasta, sem IA ou sem modelo", async () => {
  let onboarding = { done: false, project: { dir: "", valid: false, git: false }, ready_providers: [] as string[], missing: ["project", "ai"] };
  const server = new FakeServer()
    .on("GET /api/onboarding", () => onboarding)
    .on("POST /api/onboarding/choose-folder", () => {
      onboarding = { ...onboarding, project, missing: ["ai"] };
      return project;
    });
  const user = renderApp(server, "/welcome");
  expect(await screen.findByRole("button", { name: "Continue" })).toBeDisabled();
  await user.click(screen.getByRole("button", { name: "Choose folder" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Continue" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(screen.getByRole("button", { name: "Continue" })).toBeDisabled();
  onboarding = { ...onboarding, ready_providers: ["gemini"], missing: ["model"] };
  expect(await screen.findByLabelText("Agents' model", {}, { timeout: 4000 })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Continue" })).toBeDisabled();
});

it("mostra por que ainda não dá para concluir e deixa tentar de novo", async () => {
  const server = new FakeServer()
    .on("GET /api/onboarding", { done: false, project, ready_providers: ["claude-code"], missing: [] })
    .on("POST /api/onboarding/complete", new FakeError(409, "onboarding_incomplete", "still missing: ai"));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Continue" }));
  await user.click(screen.getByRole("button", { name: "Continue" }));
  const start = await screen.findByRole("button", { name: "Start with 4 agents" });
  await waitFor(() => expect(start).toBeEnabled());
  await user.click(start);
  expect(await screen.findByText("still missing: ai")).toBeInTheDocument();
  expect(start).toBeEnabled();
});
