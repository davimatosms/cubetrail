import { screen, waitFor } from "@testing-library/react";
import { buildAgent, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const project = { dir: "/projeto", valid: true, git: true, branch: "main" };

it("leva quem é novo a criar o primeiro agente e abre a conversa dele", async () => {
  let done = false;
  const server = new FakeServer()
    .on("GET /api/onboarding", () => ({ done, project, ready_providers: ["ollama"], missing: [] }))
    .on("POST /api/agents", buildAgent("coder", "Nico"))
    .on("PUT /api/agents/coder/soul", undefined)
    .on("POST /api/onboarding/complete", () => {
      done = true;
      return { onboarding_done: true };
    });
  const user = renderApp(server, "/activity");
  expect(await screen.findByRole("heading", { name: "Welcome to CubeTrail" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(screen.getByRole("heading", { name: "Connect an AI" })).toHaveFocus();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(await screen.findByRole("button", { name: /Personal agent/ })).toHaveAttribute("aria-pressed", "true");
  await user.click(screen.getByRole("button", { name: "Continue" }));
  await user.clear(screen.getByLabelText("Name"));
  expect(screen.getByRole("button", { name: "Create agent" })).toBeDisabled();
  await user.type(screen.getByLabelText("Name"), "Nico");
  await user.click(screen.getByRole("button", { name: "Create Nico" }));
  expect(await screen.findByLabelText("Message Coder")).toHaveFocus();
  expect(screen.getByRole("heading", { level: 1, name: "Coder is here" })).toBeInTheDocument();
  expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/agents", "PUT /api/agents/coder/soul", "POST /api/onboarding/complete"]);
  expect(server.requests[0]?.body).toMatchObject({ name: "Nico", color: "ice", accessory: "bowtie", permissions: { write_files: "ask" } });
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

it("mostra por que ainda não dá para concluir", async () => {
  const server = new FakeServer()
    .on("GET /api/onboarding", { done: false, project, ready_providers: ["ollama"], missing: [] })
    .on("POST /api/agents", buildAgent("coder", "Coder"))
    .on("PATCH /api/agents/coder", buildAgent("coder", "Coder"))
    .on("PUT /api/agents/coder/soul", undefined)
    .on("POST /api/onboarding/complete", new FakeError(409, "onboarding_incomplete", "still missing: ai"));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Continue" }));
  await user.click(screen.getByRole("button", { name: "Continue" }));
  await screen.findByRole("heading", { name: "Create your first agent" });
  await user.click(await screen.findByRole("button", { name: "Continue" }));
  await user.click(screen.getByRole("button", { name: "Create Personal agent" }));
  expect(await screen.findByText("still missing: ai")).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Create Personal agent" }));
  await waitFor(() => expect(server.requests.filter(({ route }) => route === "POST /api/agents")).toHaveLength(1));
});
