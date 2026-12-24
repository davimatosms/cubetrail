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
