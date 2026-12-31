import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { renderApp } from "../test/renderApp";
import { buildThread, FakeError, FakeServer } from "../test/fakeServer";

const PROJECTS = [
  { id: "p1", current: true, dir: "/Users/ana/projects/my-app", valid: true, git: true, branch: "main" },
  { id: "p2", current: false, dir: "/Users/ana/projects/landing", valid: true, git: false },
];

function installProjects() {
  let projects = PROJECTS;
  const select = (id: string) => () => void (projects = projects.map((project) => ({ ...project, current: project.id === id })));
  return new FakeServer()
    .on("GET /api/projects", () => ({ projects }))
    .on("POST /api/projects/p1/select", select("p1"))
    .on("POST /api/projects/p2/select", select("p2"))
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { title: "Fix the login", project_id: "p1" }), buildThread("t2", "coder", { title: "New hero", project_id: "p2" })] })
    .on("GET /api/threads/t1/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t2/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t2/approvals", { approvals: [] });
}

it("troca de projeto e mostra só as conversas dele", async () => {
  const user = userEvent.setup();
  renderApp(installProjects(), "/agents/coder/conversations/t1");
  const menu = await screen.findByRole("navigation", { name: "Main" });
  expect(await within(menu).findByText("Fix the login")).toBeInTheDocument();
  expect(within(menu).queryByText("New hero")).not.toBeInTheDocument();

  await user.click(await screen.findByRole("button", { name: "Project my-app" }));
  expect(screen.getByRole("menuitem", { name: "my-app ~/projects/my-app" })).toHaveAttribute("aria-current", "true");
  await user.click(screen.getByRole("menuitem", { name: "landing ~/projects/landing" }));

  expect(await screen.findByRole("button", { name: "Project landing" })).toBeInTheDocument();
  expect(await within(menu).findByText("New hero")).toBeInTheDocument();
  expect(within(menu).queryByText("Fix the login")).not.toBeInTheDocument();
});

it("abrir uma conversa de outro projeto traz o projeto dela", async () => {
  const server = installProjects();
  renderApp(server, "/agents/coder/conversations/t2");
  expect(await screen.findByRole("button", { name: "Project landing" })).toBeInTheDocument();
  expect(server.requests.filter(({ route }) => route.endsWith("/select"))).toHaveLength(1);
});

it("avisa quando outro projeto espera a pessoa", async () => {
  const server = installProjects()
    .on("GET /api/approvals", { approvals: [{ id: "a1", thread_id: "t2", agent_id: "coder", tool_name: "shell_exec", title: "x", arguments: {}, status: "pending" }] });
  const user = userEvent.setup();
  renderApp(server, "/agents/coder/conversations/t1");
  await user.click(await screen.findByRole("button", { name: "Project my-app, another project is waiting for you" }));
  expect(screen.getByRole("menuitem", { name: "landing 1 waiting for you" })).toBeInTheDocument();
});

it("com a pasta sumida, deixa ler a conversa e procurar a pasta", async () => {
  const server = installProjects()
    .on("GET /api/projects", { projects: [{ ...PROJECTS[0], valid: false, reason: "Folder not found" }] })
    .on("POST /api/onboarding/choose-folder", { dir: "/novo", valid: true, git: true })
    .on("PUT /api/projects/p1", new FakeError(409, "conflict", "an agent is working in this project"));
  const user = userEvent.setup();
  renderApp(server, "/agents/coder/conversations/t1");
  expect(await screen.findByText("The folder my-app was moved or deleted")).toBeInTheDocument();
  expect(screen.getByRole("textbox", { hidden: true }).closest("[inert]")).not.toBeNull();
  await user.click(screen.getByRole("button", { name: "Find folder" }));
  expect(await screen.findByText(/an agent is working in this project/)).toBeInTheDocument();
  expect(server.requests).toContainEqual({ route: "PUT /api/projects/p1", body: { dir: "/novo" } });
});

it("remover um projeto pede confirmação, e o último não sai", async () => {
  const server = installProjects().on("DELETE /api/projects/p2", undefined);
  const user = userEvent.setup();
  renderApp(server, "/settings");
  await user.click(await screen.findByRole("button", { name: "Remove project landing" }));
  expect(server.requests).toHaveLength(0);
  server.on("GET /api/projects", { projects: [PROJECTS[0]] });
  await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove" }));
  await waitFor(() => expect(screen.queryByRole("button", { name: "Remove project landing" })).not.toBeInTheDocument());
  expect(screen.queryByRole("button", { name: "Remove project my-app" })).not.toBeInTheDocument();
  expect(server.requests).toEqual([{ route: "DELETE /api/projects/p2", body: undefined }]);
});
