import { screen, waitFor, within } from "@testing-library/react";
import { getFileKind } from "../../domain/attachment";
import { buildMessage, buildThread, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

const REPORT = { id: "f1", name: "report.md", media_type: "text/plain", size: 4096 };
const PAGE = { id: "f2", name: "prices.html", media_type: "text/plain", size: 900 };

it("separa os tipos que têm prévia própria", () => {
  const kinds = [["a.PNG", "image/png"], ["a.pdf", "application/pdf"], ["a.md", "text/plain"], ["a.htm", "text/plain"], ["a.pdf", "text/plain"]].map(([name = "", media_type = ""]) => getFileKind({ name, media_type }));
  expect(kinds).toEqual(["image", "pdf", "markdown", "html", "text"]);
});

it("lista os arquivos dos agentes, abre a prévia e leva à conversa", async () => {
  const created = { agent_id: "coder", owner_id: "arquiteto", thread_id: "t1", created_at: "2026-01-01T12:00:00Z" };
  const server = new FakeServer()
    .on("GET /api/files", (_body: unknown, url: URL) =>
      url.searchParams.get("before") === "7" ? { files: [{ ...PAGE, ...created }], next_before: 0 } : { files: [{ ...REPORT, ...created }], next_before: 7 },
    )
    .on("GET /api/attachments/f1", "# Launch week")
    .on("GET /api/attachments/f2", "<h1>Prices</h1><script>alert(1)</script>");
  const user = renderApp(server, "/library");
  await user.click(await screen.findByRole("button", { name: "Open report.md" }));
  expect(await screen.findByRole("heading", { name: "Launch week" })).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Conversation" })).toHaveAttribute("href", "/agents/arquiteto/conversations/t1");

  await user.click(screen.getByRole("button", { name: "Show older" }));
  await user.click(await screen.findByRole("button", { name: "Open prices.html" }));
  const frame = await screen.findByTitle("prices.html");
  expect(frame).toHaveAttribute("sandbox", "");
  await user.click(screen.getByRole("button", { name: "Close preview" }));
  expect(screen.queryByTitle("prices.html")).not.toBeInTheDocument();
});

it("mostra na conversa o arquivo que o agente fez", async () => {
  const server = new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder")] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", {
      messages: [
        buildMessage({ tool_calls: [{ id: "c1", name: "fs_write", arguments: { path: "docs/report.md" } }] }),
        buildMessage({ role: "tool", content: "Saved: docs/report.md", tool_call_id: "c1", attachments: [REPORT] }),
      ],
      has_more: false,
    })
    .on("GET /api/attachments/f1", "# Launch week");
  const user = renderApp(server, "/agents/coder");
  await user.click(await screen.findByRole("button", { name: "Open report.md" }));
  const panel = screen.getByRole("complementary", { name: "Preview of report.md" });
  await waitFor(() => expect(within(panel).getByRole("heading", { name: "Launch week" })).toBeInTheDocument());
});

it("abre uma página, leva à conversa e apaga depois de confirmar", async () => {
  const page = { id: "p1", title: "Weekly status", content: "## Done\n\nFour tasks.", agent_id: "coder", owner_id: "coder", thread_id: "t1", updated_at: "2026-01-01T12:00:00Z" };
  let pages = [page];
  const server = new FakeServer()
    .on("GET /api/files", { files: [], next_before: 0 })
    .on("GET /api/pages", () => ({ pages }))
    .on("DELETE /api/pages/p1", () => {
      pages = [];
    });
  const user = renderApp(server, "/library");
  await user.click(await screen.findByRole("button", { name: /Weekly status/ }));
  const panel = screen.getByRole("complementary", { name: "Page Weekly status" });
  expect(within(panel).getByRole("heading", { name: "Done" })).toBeInTheDocument();
  expect(within(panel).getByRole("link", { name: "Conversation" })).toHaveAttribute("href", "/agents/coder/conversations/t1");
  await user.click(within(panel).getByRole("button", { name: "Delete" }));
  await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Delete" }));
  expect(await screen.findByRole("heading", { name: "Your shelf is empty" })).toBeInTheDocument();
  expect(screen.queryByRole("complementary", { name: "Page Weekly status" })).not.toBeInTheDocument();
  await user.selectOptions(screen.getByRole("combobox", { name: "Filter by agent" }), "Coder");
  expect(screen.getByRole("heading", { name: "Nothing from Coder yet" })).toBeInTheDocument();
  await user.click(screen.getByRole("button", { name: "Ask for a report" }));
  const composer = await screen.findByRole("textbox", { name: "Message Coder" });
  expect(composer).toHaveValue("Write a report about ");
  expect(composer).toHaveFocus();
});
