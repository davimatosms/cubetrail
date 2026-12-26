import { buildApproval, buildMessage } from "../test/fakeServer";
import { buildTimeline } from "./timeline";

const source = { approvals: [], draft: null, isBusy: false };
const read = { id: "c1", name: "fs_read", arguments: { path: "a/runner.go" } };

it("junta o resultado à ferramenta que o produziu, mesmo com ids repetidos", () => {
  const items = buildTimeline({
    ...source,
    isBusy: true,
    messages: [
      buildMessage({ tool_calls: [read] }),
      buildMessage({ role: "tool", tool_call_id: "c1", content: "ok" }),
      buildMessage({ tool_calls: [read] }),
      buildMessage({ role: "tool", tool_call_id: "c1", content: "erro", status: "failed" }),
      buildMessage({ tool_calls: [{ ...read, id: "c2" }] }),
    ],
  }).filter((item) => item.type === "toolActivity");
  expect(items.map(({ text, status }) => `${text} ${status}`)).toEqual(["Read runner.go complete", "Read runner.go failed", "Read runner.go running"]);
});

it("troca a ferramenta pelo pedido de aprovação e mostra o pedido que chegou antes da mensagem", () => {
  const withMessage = buildTimeline({ ...source, approvals: [buildApproval()], messages: [buildMessage({ tool_calls: [{ ...read, id: "c1" }] })] });
  expect(withMessage.map(({ type }) => type)).toEqual(["day", "approval"]);
  expect(buildTimeline({ ...source, approvals: [buildApproval()], messages: [] }).map(({ type }) => type)).toEqual(["approval"]);
  expect(buildTimeline({ ...source, approvals: [buildApproval({ status: "expired" })], messages: [] })).toEqual([]);
});

it("mostra o arquivo criado também quando a ação passou por aprovação", () => {
  const file = { id: "f1", name: "report.md", media_type: "text/plain", size: 10 };
  const items = buildTimeline({
    ...source,
    approvals: [buildApproval({ status: "approved" })],
    messages: [buildMessage({ tool_calls: [read] }), buildMessage({ role: "tool", tool_call_id: "c1", content: "ok", attachments: [file] })],
  });
  expect(items.at(-1)).toMatchObject({ type: "approval", attachments: [file] });
});

it("mostra que o agente pensa só enquanto nada mais indica isso", () => {
  const types = (change: Partial<Parameters<typeof buildTimeline>[0]>) => buildTimeline({ ...source, isBusy: true, messages: [buildMessage({ role: "user", content: "Hi" })], ...change }).map(({ type }) => type);
  expect(types({})).toEqual(["day", "message", "thinking"]);
  expect(types({ draft: { messageId: "r1", agentId: "coder", text: "" } }).at(-1)).toBe("thinking");
  expect(types({ draft: { messageId: "r1", agentId: "coder", text: "Oi" } })).not.toContain("thinking");
  expect(types({ messages: [buildMessage({ tool_calls: [read] })] })).not.toContain("thinking");
  expect(types({ approvals: [buildApproval()] })).not.toContain("thinking");
  expect(types({ isBusy: false })).not.toContain("thinking");
});
