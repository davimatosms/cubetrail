import { screen, waitFor, within } from "@testing-library/react";
import { expect, it } from "vitest";
import { buildAgent, buildApproval, buildThread, FakeServer } from "../test/fakeServer";
import { renderApp } from "../test/renderApp";

const recent = { updated_at: "2026-01-03T12:00:00Z" };

it("põe os fixados primeiro, marca o que é novo e guarda os ocultos", async () => {
  const agents = [buildAgent("coder", "Coder"), buildAgent("devops", "DevOps", { pinned: true }), buildAgent("reviewer", "Reviewer", { hidden: true })];
  const server = new FakeServer()
    .on("GET /api/agents", { agents })
    .on("GET /api/threads", { threads: [buildThread("t1", "devops", recent)] })
    .on("PATCH /api/agents/devops/listing", { ...agents[1], pinned: false });
  const user = renderApp(server, "/settings");
  const links = await screen.findAllByRole("link", { name: /Coder|DevOps|Reviewer/ });
  expect(links.map((link) => link.textContent)).toEqual([expect.stringContaining("DevOps"), expect.stringContaining("Coder")]);
  expect(await within(screen.getByRole("link", { name: /DevOps/ })).findByRole("img", { name: "New" })).toBeInTheDocument();

  await user.click(screen.getByRole("button", { name: "Options of DevOps" }));
  await user.click(screen.getByRole("menuitem", { name: "Unpin" }));
  expect(server.requests).toEqual([{ route: "PATCH /api/agents/devops/listing", body: { pinned: false } }]);

  await user.click(screen.getByRole("button", { name: "Hidden (1)" }));
  expect(screen.getByRole("link", { name: /Reviewer/ })).toBeInTheDocument();
});

it("traz de volta o agente oculto que espera a pessoa", async () => {
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [buildAgent("coder", "Coder", { hidden: true })] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/approvals", { approvals: [buildApproval({ thread_id: "t1" })] });
  renderApp(server, "/settings");
  expect(await screen.findByText("Needs you")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: /Hidden/ })).not.toBeInTheDocument();
});

it("abrir o agente conta como ler", async () => {
  const agent = buildAgent("coder", "Coder");
  const server = new FakeServer()
    .on("GET /api/agents", { agents: [agent] })
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", recent)] })
    .on("PATCH /api/agents/coder/listing", { ...agent, seen_at: "2026-01-04T12:00:00Z" });
  renderApp(server, "/agents/coder");
  await waitFor(() => expect(server.requests).toEqual([{ route: "PATCH /api/agents/coder/listing", body: { unread: false } }]));
  await waitFor(() => expect(screen.queryByRole("img", { name: "New" })).not.toBeInTheDocument());
});
