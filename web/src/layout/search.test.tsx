import { screen, waitFor, within } from "@testing-library/react";
import { buildMessage, buildThread, FakeServer } from "../test/fakeServer";
import { renderApp } from "../test/renderApp";

function serverWithHistory() {
  const old = buildMessage({ id: "antiga", position: 5, content: "The login button is broken" });
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { title: "Sessão" })] })
    .on("GET /api/threads/t1/approvals", { approvals: [] })
    .on("GET /api/threads/t1/messages", (_: unknown, url: URL) =>
      url.searchParams.has("before") ? { messages: [old], has_more: false } : { messages: [buildMessage({ position: 90, content: "Latest" })], has_more: true },
    )
    .on("GET /api/search", (_: unknown, url: URL) => ({
      messages: url.searchParams.get("q") === "login" ? [{ position: 5, thread_id: "t1", role: "agent", created_at: old.created_at, snippet: [{ text: "The ", is_match: false }, { text: "login", is_match: true }] }] : [],
    }));
}

it("acha uma mensagem antiga e abre a conversa nela", async () => {
  const user = renderApp(serverWithHistory(), "/agents/arquiteto");
  await screen.findByLabelText("Message Architect");
  await user.keyboard("{Control>}k{/Control}");
  await user.type(await screen.findByRole("combobox"), "login");
  const option = await screen.findByRole("option", { name: /The login/ });
  expect(option).toHaveAttribute("aria-selected", "true");
  await user.keyboard("{Enter}");
  expect(await screen.findByText("The login button is broken")).toBeInTheDocument();
  expect(screen.getByText("The login button is broken").closest("li")).toHaveClass("found-message");
  expect(screen.queryByRole("combobox")).not.toBeInTheDocument();
});

it("acha agentes e conversas sem depender de acentos, e avisa quando não há nada", async () => {
  const user = renderApp(serverWithHistory(), "/agents/arquiteto");
  await user.click(await screen.findByRole("button", { name: "Search" }));
  const input = await screen.findByRole("combobox");
  expect(within(screen.getByRole("listbox")).getAllByRole("option")).toHaveLength(3);
  await user.type(input, "sessao");
  await waitFor(() => expect(screen.getAllByRole("option")).toHaveLength(1));
  await user.type(input, " zzz");
  expect(await screen.findByText("Nothing found")).toBeInTheDocument();
});

it("abre uma conversa nova e as configurações pelo teclado", async () => {
  const user = renderApp(serverWithHistory(), "/agents/coder");
  await screen.findByLabelText("Message Coder");
  await user.keyboard("{Control>}{Shift>}o{/Shift}{/Control}");
  expect(await screen.findByText("What are we going to do?")).toBeInTheDocument();
  await user.keyboard("{Control>},{/Control}");
  expect(await screen.findByRole("heading", { name: "Settings" })).toBeInTheDocument();
});
