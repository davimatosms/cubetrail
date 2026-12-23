import { screen, waitFor, within } from "@testing-library/react";
import { describeFrequency, parseFrequency, toCron, type Schedule } from "../../domain/schedule";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const schedule: Schedule = {
  id: "s1", thread_id: "t1", agent_id: "coder", title: "Atualizar", prompt: "Atualize.", cron: "*/7 3 * * *", timezone: "America/Sao_Paulo", enabled: true, next_run_at: null,
  last_run: { id: "r1", scheduled_for: "2026-12-22T09:00:00Z", status: "waiting_approval", started_at: "2026-12-22T09:00:00Z", finished_at: null },
};

it("traduz a frequência nos dois sentidos e preserva o que não conhece", () => {
  const texts = { "0 9 * * *": "todo dia às 9:00", "30 18 * * 1-5": "dias úteis às 18:30", "5 0 * * 0": "todo domingo às 0:05", "0 8 * * 1": "toda segunda às 8:00", "0 8 * * 1,3": "segunda e quarta às 8:00", "0 * * * *": "a cada hora", "*/7 3 * * *": "horário personalizado (*/7 3 * * *)" };
  for (const [cron, text] of Object.entries(texts)) {
    expect(describeFrequency(cron)).toBe(text);
    expect(toCron(parseFrequency(cron))).toBe(cron);
  }
});

it("fala de datas próximas em palavras", () => {
  const now = new Date(2026, 11, 23, 23, 30);
  const at = (day: number) => formatMoment(new Date(2026, 11, day, 9), now);
  expect([at(22), at(23), at(24), at(28), at(30), at(13)]).toEqual(["Ontem, 09:00", "Hoje, 09:00", "Amanhã, 09:00", "Segunda, 09:00", "30 de dezembro, 09:00", "13 de dezembro, 09:00"]);
});

it("cria uma tarefa nos dias escolhidos", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [] }).on("POST /api/schedules", undefined);
  const user = renderApp(server, "/agendadas");
  await waitFor(() => expect(screen.getByRole("button", { name: "Nova tarefa" })).toBeEnabled());
  await user.click(screen.getByRole("button", { name: "Nova tarefa" }));
  await user.type(screen.getByLabelText("Nome"), "Revisar");
  await user.type(screen.getByLabelText("O que fazer"), "Revise o código.");
  await user.selectOptions(screen.getByLabelText("Quem faz"), "coder");
  await user.selectOptions(screen.getByLabelText("Frequência"), "weekly");
  await user.click(screen.getByRole("checkbox", { name: "quinta" }));
  await user.click(screen.getByRole("button", { name: "Criar tarefa" }));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ body: { agent_id: "coder", title: "Revisar", cron: "0 9 * * 1,4", enabled: true } }));
  await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
});

it("pausa sem perder os outros campos e mostra quem espera resposta", async () => {
  const server = new FakeServer().on("GET /api/schedules", { schedules: [schedule] }).on("PUT /api/schedules/s1", undefined);
  const user = renderApp(server, "/agendadas");
  const active = await screen.findByRole("region", { name: "Ativas" });
  expect(within(active).getByRole("link", { name: "Esperando sua resposta" })).toBeInTheDocument();
  await user.click(within(active).getByRole("switch"));
  await waitFor(() => expect(server.requests[0]?.body).toEqual({ title: "Atualizar", prompt: "Atualize.", cron: "*/7 3 * * *", timezone: "America/Sao_Paulo", enabled: false }));
});
