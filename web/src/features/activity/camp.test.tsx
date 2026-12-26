import { screen, within } from "@testing-library/react";
import { chooseCampTeam } from "../../domain/camp";
import { buildAgent, buildApproval, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const crowd = Array.from({ length: 14 }, (_, i) => buildAgent(`a${i}`, `Agent ${i}`));

it("mostra cada agente no seu estado, e clicar abre a conversa certa", async () => {
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder"), buildAgent("devops", "DevOps")] })
    .on("GET /api/threads", { threads: [buildThread("recente", "coder"), buildThread("pedido", "coder")] })
    .on("GET /api/approvals", { approvals: [buildApproval({ thread_id: "pedido" })] });
  renderApp(server, "/activity");
  const camp = await screen.findByRole("region", { name: "Camp" });
  expect(await within(camp).findByRole("link", { name: /Coder.*Needs you/ })).toHaveAttribute("href", "/agents/coder/conversations/pedido");
  expect(within(camp).getByRole("link", { name: /DevOps.*Resting/ })).toHaveAttribute("href", "/agents/devops");
});

it("com mais agentes do que lugares, quem espera a pessoa sempre aparece", () => {
  const { team, leftOut } = chooseCampTeam(crowd, new Set(["a13"]));
  expect(team.map(({ id }) => id)).toEqual([...crowd.slice(0, 11).map(({ id }) => id), "a13"]);
  expect(leftOut).toBe(2);
});

it("um agente oculto só aparece quando espera a pessoa", () => {
  const hidden = buildAgent("oculto", "Oculto", { hidden: true });
  expect(chooseCampTeam([hidden], new Set()).team).toEqual([]);
  expect(chooseCampTeam([hidden], new Set(["oculto"])).team).toEqual([hidden]);
});
