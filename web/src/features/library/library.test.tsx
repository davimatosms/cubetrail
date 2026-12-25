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
