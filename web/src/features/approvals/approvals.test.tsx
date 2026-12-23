import { screen, waitFor } from "@testing-library/react";
import { describeApproval } from "../../domain/approval";
import { buildApproval, buildThread, FakeError, FakeServer } from "../../test/fakeServer";
import { renderApp } from "../../test/renderApp";

function serverWithApproval(approval = buildApproval()) {
  return new FakeServer()
    .on("GET /api/threads", { threads: [buildThread("t1", "coder", { busy: true })] })
    .on("GET /api/threads/t1/messages", { messages: [], has_more: false })
    .on("GET /api/threads/t1/approvals", { approvals: [approval] });
}

it("abre a mudança ao lado e envia a decisão", async () => {
  const server = serverWithApproval().on("POST /api/approvals/a1/decision", buildApproval({ status: "approved" }));
  const user = renderApp(server, "/agentes/coder");
  expect(await screen.findByRole("complementary", { name: "Mudança em guard.go" })).toHaveTextContent("maxSteps int");
  await user.click(screen.getByRole("button", { name: "Aprovar" }));
  expect(server.requests).toEqual([{ route: "POST /api/approvals/a1/decision", body: { decision: "approved" } }]);
});

it("não deixa responder o que já expirou e explica a recusa do servidor", async () => {
  const server = serverWithApproval().on("POST /api/approvals/a1/decision", new FakeError(409, "conflict", "esta aprovação já foi respondida"));
  const user = renderApp(server, "/agentes/coder");
  await user.click(await screen.findByRole("button", { name: "Recusar" }));
  expect(await screen.findByText("esta aprovação já foi respondida")).toBeInTheDocument();
  server.emit("approval.resolved", "t1", buildApproval({ status: "expired" }));
  server.on("GET /api/threads/t1/approvals", { approvals: [buildApproval({ status: "expired" })] });
  await waitFor(() => expect(screen.queryByRole("button", { name: "Aprovar" })).not.toBeInTheDocument());
});

it("mostra o comando inteiro, com caracteres invisíveis à vista", () => {
  const { question, facts } = describeApproval(buildApproval({ title: "Rodar comando", details: { command: "ls \u202egnp", dir: "/projeto" } }));
  expect(question).toBe("Posso rodar comando?");
  expect(facts).toEqual([
    { label: "Comando", value: "ls \\u202egnp", isCode: true },
    { label: "Pasta", value: "/projeto", isCode: true },
  ]);
});

it("lista no commit os arquivos sem comparação", () => {
  const { facts, files } = describeApproval(
    buildApproval({ title: "Fazer commit", details: { branch: "main", message: "feat: x", files: [{ path: "a.go", change: "changed", diff: { added: 1, removed: 0, lines: [], truncated: false } }, { path: "logo.png", change: "created" }] } }),
  );
  expect(files.map(({ path }) => path)).toEqual(["a.go"]);
  expect(facts.at(-1)?.value).toBe("logo.png");
});
