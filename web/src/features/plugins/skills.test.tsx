import { screen, waitFor, within } from "@testing-library/react";
import { FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const notes = { name: "release-notes", description: "Writes the notes", steps: "1. List", origin: "", agent_ids: ["arquiteto", "coder"] };
const deploy = { name: "deploy", description: "Publishes the site", steps: "1. Build", origin: ".claude/skills", agent_ids: ["coder"] };

it("mostra o erro no campo e cria a skill", async () => {
  const server = new FakeServer().on("POST /api/skills", new FakeError(400, "invalid_field", "use lowercase", "name"));
  const user = renderApp(server, "/plugins");
  await user.click(await screen.findByRole("link", { name: "Skills" }));
  await user.click(await screen.findByRole("button", { name: "New skill" }));
  await user.type(screen.getByLabelText("Name"), "notes");
  await user.type(screen.getByLabelText("When to use it"), "Writes");
  await user.type(screen.getByLabelText("Steps"), "Go");
  await user.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByText("use lowercase")).toBeInTheDocument();
  server.on("POST /api/skills", undefined).on("GET /api/skills", { skills: [notes] });
  await user.click(screen.getByRole("button", { name: "Save" }));
  expect(await screen.findByRole("button", { name: "release-notes" })).toBeInTheDocument();
  expect(server.requests.at(-1)).toEqual({ route: "POST /api/skills", body: { name: "notes", description: "Writes", steps: "Go" } });
});

it("só deixa apagar as da pessoa", async () => {
  const server = new FakeServer().on("GET /api/skills", { skills: [notes, deploy] }).on("DELETE /api/skills/release-notes", undefined);
  const user = renderApp(server, "/plugins/skills");
  await user.click(await screen.findByRole("button", { name: "deploy" }));
  expect(screen.getByText(/edit .claude\/skills\/deploy\/SKILL.md/)).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Delete" })).not.toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Close" }));
  await user.click(screen.getByRole("button", { name: "release-notes" }));
  await user.click(screen.getByRole("button", { name: "Delete" }));
  await user.click(screen.getByRole("button", { name: "Delete" }));
  await waitFor(() => expect(server.requests).toEqual([{ route: "DELETE /api/skills/release-notes", body: undefined }]));
});

it("desliga a skill só para um agente", async () => {
  const agent = { id: "coder", slug: "coder" };
  const server = new FakeServer()
    .on("GET /api/skills", { skills: [notes, deploy] })
    .on("GET /api/agents/coder/soul", { content: "" })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("PATCH /api/agents/coder", agent)
    .on("PUT /api/skills/release-notes/agents", undefined);
  const user = renderApp(server, "/agents/coder/edit");
  const skills = within(await screen.findByRole("group", { name: "Skills it can use" }));
  await user.click(skills.getByRole("checkbox", { name: "release-notes" }));
  await user.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(server.requests.slice(1)).toEqual([{ route: "PUT /api/skills/release-notes/agents", body: { agent_ids: ["arquiteto"] } }]));
});
