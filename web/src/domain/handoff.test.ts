import { expect, it } from "vitest";
import { buildMessage, buildThread } from "../test/fakeServer";
import type { Message } from "./conversation";
import { buildTimeline } from "./timeline";

const threads = [buildThread("t2", "coder")];
const handed = (id: string) => buildMessage({ id, role: "event", agent_id: "arquiteto", linked_thread_id: "t2" });
const answered = (id: string, status: Message["status"] = "complete") => buildMessage({ id, role: "event", agent_id: "coder", linked_thread_id: "t2", status });

function readHandoffs(messages: Message[]) {
  const items = buildTimeline({ messages, approvals: [], draft: null, isBusy: false, threads });
  return items.filter(({ type }) => type !== "day").map((item) => (item.type === "handoff" ? `${item.id} ${item.handoff.status}${item.handoff.isFollowUp ? " de novo" : ""}` : item.type));
}

it("cada entrega tem um cartão, e a resposta só muda a entrega aberta", () => {
  expect(readHandoffs([handed("a"), answered("b"), handed("c"), answered("d", "failed")])).toEqual(["a finished", "c failed de novo"]);
});

it("uma entrega interrompida não rouba a resposta da seguinte", () => {
  expect(readHandoffs([handed("a"), handed("b"), answered("c")])).toEqual(["a running", "b finished de novo"]);
});

it("a resposta de uma entrega que não foi carregada continua sendo um aviso", () => {
  expect(readHandoffs([answered("a")])).toEqual(["event"]);
});
