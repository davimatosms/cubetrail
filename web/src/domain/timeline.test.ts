import { buildApproval, buildMessage } from "../test/fakeServer";
import type { Message } from "./conversation";
import { buildTimeline, foldSteps } from "./timeline";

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

describe("os passos de cada resposta", () => {
  const user = (content: string) => buildMessage({ role: "user", content });
  const uses = (id: string, change = {}) => [buildMessage({ content: "", tool_calls: [{ ...read, id }] }), buildMessage({ role: "tool", tool_call_id: id, content: "ok", ...change })];
  const fold = (change: Partial<Parameters<typeof buildTimeline>[0]> & { messages: Message[] }) => foldSteps(buildTimeline({ ...source, ...change }), change.isBusy ?? false);
  const types = (change: Parameters<typeof fold>[0]) => fold(change).map(({ type }) => type);

  it("ficam em uma linha no fim de cada uma", () => {
    const items = fold({ messages: [user("a"), ...uses("c1"), buildMessage({ content: "b" }), ...uses("c2"), user("c"), ...uses("c3", { status: "failed" }), buildMessage({ content: "d" })] });
    expect(items.map(({ type }) => type)).toEqual(["day", "message", "message", "steps", "message", "message", "steps"]);
    expect(items.flatMap((item) => (item.type === "steps" ? [item.activities.map(({ status }) => status)] : []))).toEqual([["complete", "complete"], ["failed"]]);
  });

  it("não aparecem enquanto o agente trabalha, e os três pontos dizem que ele continua", () => {
    const running = buildMessage({ content: "", tool_calls: [{ ...read, id: "c2" }] });
    expect(types({ isBusy: true, messages: [user("a"), ...uses("c1"), buildMessage({ content: "b" }), running] })).toEqual(["day", "message", "message", "thinking"]);
    expect(types({ isBusy: true, messages: [user("a"), ...uses("c1")] })).toEqual(["day", "message", "thinking"]);
  });

  it("vêm antes do pedido que espera a pessoa", () => {
    const messages = [user("a"), ...uses("c0"), buildMessage({ content: "b", tool_calls: [read] })];
    expect(types({ isBusy: true, approvals: [buildApproval()], messages })).toEqual(["day", "message", "message", "steps", "approval"]);
  });

  it("deixam à vista os arquivos que o agente mostrou", () => {
    const attachments = [{ id: "f1", name: "a.png", media_type: "image/png", size: 10 }];
    expect(types({ messages: [user("a"), ...uses("c1", { attachments }), buildMessage({ content: "b" })] })).toEqual(["day", "message", "files", "message", "steps"]);
  });

  it("vêm antes dos arquivos mudados, que ficam na resposta certa mesmo depois de desfazer", () => {
    const first = { ...user("a"), id: "m1" };
    const second = { ...user("c"), id: "m2" };
    const undone = buildMessage({ id: "e1", role: "event", agent_id: "", content: "Changes undone in a.go" });
    const changes = [{ message_id: "m1", files: 2, restored: 2, kept: 0 }, { message_id: "m2", files: 1, restored: 0, kept: 0 }];
    const messages = [first, ...uses("c1"), buildMessage({ content: "b" }), second, ...uses("c2"), buildMessage({ content: "d" }), undone];
    const items = foldSteps(buildTimeline({ ...source, messages }), false, changes);
    expect(items.map(({ type }) => type)).toEqual(["day", "message", "message", "steps", "changes", "message", "message", "steps", "changes", "event"]);
    expect(items.flatMap((item) => (item.type === "changes" ? [item.changes.message_id] : []))).toEqual(["m1", "m2"]);
  });
});
