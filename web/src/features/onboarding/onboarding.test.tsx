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
  const user = renderApp(server, "/atividade");
  expect(await screen.findByRole("heading", { name: "Boas-vindas ao CubeTrail" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continuar" }));
  expect(screen.getByRole("heading", { name: "Conecte uma IA" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Continuar" }));
  await user.click(await screen.findByRole("button", { name: "Conversar com Arquiteto" }));
  expect(await screen.findByRole("link", { name: "Atividade" })).toBeInTheDocument();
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
  const user = renderApp(server, "/primeiro-uso");
  expect(await screen.findByRole("button", { name: "Continuar" })).toBeDisabled();
  await user.click(screen.getByRole("button", { name: "Escolher pasta" }));
  await waitFor(() => expect(screen.getByRole("button", { name: "Continuar" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "Continuar" }));
  expect(screen.getByRole("button", { name: "Continuar" })).toBeDisabled();
  onboarding = { ...onboarding, ready_providers: ["gemini"], missing: ["model"] };
  expect(await screen.findByLabelText("Modelo dos agentes", {}, { timeout: 4000 })).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Continuar" })).toBeDisabled();
});

it("mostra por que ainda não dá para concluir", async () => {
  const server = new FakeServer()
    .on("GET /api/onboarding", { done: false, project, ready_providers: ["ollama"], missing: [] })
    .on("POST /api/onboarding/complete", new FakeError(409, "onboarding_incomplete", "ainda falta: ai"));
  const user = renderApp(server, "/primeiro-uso");
  await user.click(await screen.findByRole("button", { name: "Continuar" }));
  await user.click(screen.getByRole("button", { name: "Continuar" }));
  await user.click(await screen.findByRole("button", { name: "Conversar com Arquiteto" }));
  expect(await screen.findByText("ainda falta: ai")).toBeInTheDocument();
});
