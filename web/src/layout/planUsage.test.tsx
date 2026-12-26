import { screen } from "@testing-library/react";
import { FakeServer } from "../test/fakeServer";
import { renderApp } from "../test/renderApp";
import { formatTimeLeft } from "../shared/time/formatActivityTime";

const inOneHour = () => new Date(Date.now() + 3_630_000).toISOString();

it("mostra o uso do plano ao passar o mouse ou focar Activity", async () => {
  const server = new FakeServer()
    .on("GET /api/claude-code", { installed: true, signed_in: true, plan: "pro" })
    .on("GET /api/claude-code/usage", { five_hours: { used_percent: 14, resets_at: inOneHour() }, week: { used_percent: 34, resets_at: inOneHour() }, updated_at: new Date().toISOString() })
    .on("GET /api/chatgpt", { signed_in: true, plan_allowed: true, signing_in: false, usage_page: "https://chatgpt.com/settings/usage" });
  const user = renderApp(server, "/agents/coder");
  const activity = await screen.findByRole("link", { name: "Activity" });
  await user.hover(activity);
  expect(await screen.findByRole("meter", { name: "Last 5 hours" })).toHaveAttribute("aria-valuenow", "14");
  expect(screen.getByRole("meter", { name: "This week" })).toHaveAttribute("aria-valuenow", "34");
  expect(screen.getByText("Resets in 1 h 0 min")).toBeInTheDocument();
  expect(await screen.findByRole("link", { name: "See usage" })).toHaveAttribute("href", "https://chatgpt.com/settings/usage");
  await user.unhover(activity);
  expect(screen.queryByRole("region", { name: "Plan usage" })).not.toBeInTheDocument();

  activity.focus();
  expect(await screen.findByRole("region", { name: "Plan usage" })).toBeInTheDocument();
  await user.keyboard("{Escape}");
  expect(screen.queryByRole("region", { name: "Plan usage" })).not.toBeInTheDocument();
});

it("explica quando ainda não há resposta do Claude", async () => {
  const user = renderApp(new FakeServer().on("GET /api/claude-code", { installed: true, signed_in: true }), "/agents/coder");
  await user.hover(await screen.findByRole("link", { name: "Activity" }));
  expect(await screen.findByText(/after the next answer/)).toBeInTheDocument();
});

it("diz quanto tempo falta", () => {
  const now = new Date("2026-01-01T12:00:00Z");
  expect([30, 720, 11_520].map((seconds) => formatTimeLeft(new Date(now.getTime() + seconds * 1000), now))).toEqual(["less than a minute", "12 min", "3 h 12 min"]);
});
