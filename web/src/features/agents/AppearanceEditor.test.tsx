import { screen, waitFor, within } from "@testing-library/react";
import { expect, it } from "vitest";
import { buildAgent, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

function openEditor() {
  const server = new FakeServer()
    .on("GET /api/agents/coder/soul", { content: "Be brief." })
    .on("GET /api/agents/coder/memory", { content: "" })
    .on("PATCH /api/agents/coder", buildAgent("coder", "Coder"));
  return { server, user: renderApp(server, "/agents/coder/edit") };
}

it("veste o pinguim e só salva com o agente", async () => {
  const { server, user } = openEditor();
  await user.click(await screen.findByRole("button", { name: "Customize penguin" }));
  const editor = within(screen.getByRole("dialog", { name: "Customize penguin" }));

  await user.click(editor.getByRole("button", { name: "Head" }));
  expect(editor.getByRole("button", { name: "Headphones" })).toHaveAttribute("aria-pressed", "true");
  await user.click(editor.getByRole("button", { name: "Cap" }));
  await user.click(editor.getByRole("button", { name: "Red" }));
  await user.click(editor.getByRole("button", { name: "Outfit" }));
  await user.click(editor.getByRole("button", { name: "Lab coat" }));
  await user.click(editor.getByRole("button", { name: "Undo" }));
  await user.click(within(editor.getByRole("group", { name: "Outfit" })).getByRole("button", { name: "Hoodie" }));
  const parts = within(editor.getByRole("group", { name: "Parts" }));
  await user.click(parts.getByRole("button", { name: "Hand" }));
  await user.click(editor.getAllByRole("button", { name: "Done" }).at(-1) as HTMLElement);
  expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  expect(server.requests).toHaveLength(0);

  await user.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(server.requests[0]).toMatchObject({ body: { look: { head: "cap", outfit: "hoodie", neck: "scarf", hand: "mug", tints: { head: "#e5484d" } } } }));
});

it("fechar não muda a aparência", async () => {
  const { server, user } = openEditor();
  await user.click(await screen.findByRole("button", { name: "Customize penguin" }));
  const editor = within(screen.getByRole("dialog"));
  await user.click(editor.getByRole("button", { name: "Surprise me" }));
  expect(editor.getByRole("button", { name: "Undo" })).toBeEnabled();
  await user.click(editor.getByRole("button", { name: "Close without changing" }));
  await user.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(server.requests[0]?.route).toBe("PATCH /api/agents/coder"));
  expect((server.requests[0]?.body as { look?: unknown }).look ?? null).toBeNull();
});
