import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MemoryRouter } from "react-router";
import { App } from "./App";
import { createSampleWorkspace } from "./data/createSampleWorkspace";
import { WorkspaceProvider } from "./state/WorkspaceProvider";

afterEach(cleanup);

function renderAppAt(path: string) {
  render(
    <WorkspaceProvider initialWorkspace={createSampleWorkspace(new Date())}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </WorkspaceProvider>,
  );
  return userEvent.setup();
}

it("aprova a mudança e tira o aviso de espera de toda a tela", async () => {
  const user = renderAppAt("/agentes/coder");
  expect(screen.getAllByText("Esperando sua resposta")).toHaveLength(2);
  await user.click(screen.getByRole("button", { name: "Aprovar" }));
  expect(screen.getByText("Você aprovou")).toBeInTheDocument();
  expect(screen.queryByText("Esperando sua resposta")).not.toBeInTheDocument();
});

it("fecha e reabre a mudança de código", async () => {
  const user = renderAppAt("/agentes/coder");
  await user.click(screen.getByRole("button", { name: "Fechar mudança" }));
  expect(screen.queryByRole("complementary")).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: /Ver mudança/ }));
  expect(screen.getByRole("complementary", { name: "Mudança em guard.go" })).toBeInTheDocument();
});

it("envia com Enter e quebra linha com Shift+Enter", async () => {
  const user = renderAppAt("/agentes/devops");
  const composer = screen.getByRole("textbox", { name: "Mensagem para DevOps" });
  await user.type(composer, "Rode{Shift>}{Enter}{/Shift}os testes{Enter}");
  expect(within(screen.getByRole("log")).getByText(/Rode\s+os testes/)).toBeInTheDocument();
  expect(composer).toHaveValue("");
});

it("abre direto no primeiro agente", () => {
  renderAppAt("/");
  expect(screen.getByRole("heading", { level: 1, name: "Arquiteto" })).toBeInTheDocument();
});
