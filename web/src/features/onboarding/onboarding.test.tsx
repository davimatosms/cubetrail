import { screen, waitFor } from "@testing-library/react";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const project = { dir: "/projeto", valid: true, git: true, branch: "main" };

it("leva quem é novo aos três passos e abre o primeiro agente", async () => {
  let done = false;
  const server = new FakeServer()
    .on("GET /api/onboarding", () => ({ done, project, ready_providers: ["ollama"], missing: [] }))
    .on("POST /api/onboarding/complete", () => {
      done = true;
      return { onboarding_done: true };
    });
  const user = renderApp(server, "/activity");
  expect(await screen.findByRole("heading", { name: "Welcome to CubeTrail" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  expect(screen.getByRole("heading", { name: "Connect an AI" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continue" }));
  await user.click(await screen.findByRole("button", { name: "Talk to Architect" }));
  expect(await screen.findByRole("link", { name: "Activity" })).toBeInTheDocument();
  expect(server.requests.map(({ route }) => route)).toEqual(["POST /api/onboarding/complete"]);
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
    .on("POST /api/onboarding/complete", new FakeError(409, "onboarding_incomplete", "still missing: ai"));
  const user = renderApp(server, "/welcome");
  await user.click(await screen.findByRole("button", { name: "Continue" }));
  await user.click(screen.getByRole("button", { name: "Continue" }));
  await user.click(await screen.findByRole("button", { name: "Talk to Architect" }));
  expect(await screen.findByText("still missing: ai")).toBeInTheDocument();
});
