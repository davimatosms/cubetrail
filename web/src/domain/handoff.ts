import type { Thread } from "./conversation";

export type HandoffStatus = "running" | "finished" | "failed";
export type HandoffStep = "done" | "current" | "ahead";

/** Uma tarefa que um agente passou a outro, vista na conversa de quem passou. */
export interface Handoff {
  authorId?: string;
  /** A conversa em que o colega trabalha. */
  threadId: string;
  colleagueId: string;
  status: HandoffStatus;
  /** O colega já tinha recebido outra tarefa nessa conversa, então o título dela não é o desta. */
  isFollowUp: boolean;
}

export function describeHandoff({ status }: Handoff, colleague: string, thread: Pick<Thread, "busy">, isWaitingForUser: boolean): string {
  if (status === "finished") return `${colleague} finished the task`;
  if (status === "failed") return `${colleague} did not finish the task`;
  if (isWaitingForUser) return `${colleague} needs you`;
  // Fora do trabalho e sem resposta: ainda não começou, ou o app fechou no meio.
  return thread.busy ? `${colleague} is on it` : `Task for ${colleague}`;
}

export function findHandoffSteps({ status }: Handoff, { busy }: Pick<Thread, "busy">): { label: string; step: HandoffStep }[] {
  const isOver = status !== "running";
  return [
    { label: "Sent", step: "done" },
    { label: "Working", step: isOver ? "done" : busy ? "current" : "ahead" },
    { label: "Answered", step: status === "finished" ? "done" : "ahead" },
  ];
}
