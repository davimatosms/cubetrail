import type { Attachment } from "./attachment";
import type { Approval } from "./approval";
import type { Draft, Message, Thread } from "./conversation";
import type { Handoff } from "./handoff";
import type { AnswerChanges } from "./fileUndo";
import { describeToolCall, isVisibleTool } from "./toolActivity";

export type ToolActivityStatus = "running" | "complete" | "failed" | "interrupted";

export type TimelineItem =
  | { type: "day"; id: string; date: Date }
  | { type: "message"; id: string; author: "user" | "agent"; agentId?: string; text: string; attachments?: Attachment[]; isInterrupted?: boolean; isWriting?: boolean }
  /** O que outro agente pediu ao dono da conversa. `isAnswer`: devolveu o trabalho que tinha recebido dele. */
  | { type: "task"; id: string; agentId?: string; text: string; originThreadId: string; isAnswer: boolean }
  /** `isByUser`: algo que a pessoa fez, como desfazer mudanças. */
  | { type: "event"; id: string; text: string; isFailure: boolean; isByUser?: boolean; linkedThreadId?: string }
  /** `text` é o aviso original, para quando não há mais o que mostrar no cartão. */
  | { type: "handoff"; id: string; text: string; handoff: Handoff }
  | { type: "toolActivity"; id: string; tool: string; text: string; status: ToolActivityStatus; output?: string; attachments?: Attachment[] }
  | { type: "approval"; id: string; approval: Approval; attachments?: Attachment[] }
  | { type: "thinking"; id: string };

export type ToolActivity = Extract<TimelineItem, { type: "toolActivity" }>;

/** O que a conversa mostra: as ferramentas de uma resposta viram uma linha só. */
export type ConversationItem =
  | Exclude<TimelineItem, ToolActivity>
  | { type: "steps"; id: string; activities: ToolActivity[] }
  /** Arquivos que uma ferramenta mostrou. Ficam à vista mesmo com os passos fechados. */
  | { type: "files"; id: string; files: Attachment[] }
  | { type: "changes"; id: string; changes: AnswerChanges };

export interface TimelineSource {
  messages: Message[];
  approvals: Approval[];
  draft: Draft | null;
  isBusy: boolean;
  /** Dizem de quem é a conversa ligada a um aviso. */
  threads?: Thread[];
}

/** Junta mensagens, ferramentas e aprovações na ordem em que a pessoa deve ler. */
export function buildTimeline({ messages, approvals, draft, isBusy, threads = [] }: TimelineSource): TimelineItem[] {
  const items: TimelineItem[] = [];
  const remainingApprovals = [...approvals];
  let lastDay = "";

  for (const message of messages) {
    const date = new Date(message.created_at);
    if (date.toDateString() !== lastDay) {
      lastDay = date.toDateString();
      items.push({ type: "day", id: `day-${message.id}`, date });
    }
    if (message.role === "tool") {
      finishToolActivity(items, message);
      continue;
    }
    if (message.role === "event") {
      if (addToHandoff(items, message, threads)) continue;
      items.push({ type: "event", id: message.id, text: message.content, isFailure: message.status === "failed", isByUser: !message.agent_id, linkedThreadId: message.linked_thread_id });
      continue;
    }
    if (message.linked_thread_id) {
      const isAnswer = finishHandoff(items, message.linked_thread_id, "finished");
      items.push({ type: "task", id: message.id, agentId: message.agent_id, text: message.content, originThreadId: message.linked_thread_id, isAnswer });
      continue;
    }
    if (message.content || message.attachments?.length) {
      items.push({
        type: "message",
        id: message.id,
        author: message.role,
        agentId: message.agent_id,
        text: message.content,
        attachments: message.attachments,
        isInterrupted: message.status !== "complete",
      });
    }
    for (const call of message.tool_calls ?? []) {
      const approvalIndex = remainingApprovals.findIndex((approval) => approval.tool_call_id === call.id);
      const [approval] = approvalIndex >= 0 ? remainingApprovals.splice(approvalIndex, 1) : [];
      if (approval) items.push({ type: "approval", id: approval.id, approval });
      else if (isVisibleTool(call)) {
        items.push({ type: "toolActivity", id: `tool-${call.id}`, tool: call.name, text: describeToolCall(call), status: isBusy ? "running" : "interrupted" });
      }
    }
  }
  // O pedido pode chegar antes da mensagem que o originou.
  for (const approval of remainingApprovals) {
    if (approval.status === "pending") items.push({ type: "approval", id: approval.id, approval });
  }
  if (draft?.text) items.push({ type: "message", id: draft.messageId, author: "agent", agentId: draft.agentId, text: draft.text, isWriting: true });
  else if (isBusy && !items.some(isAlreadyShowingProgress)) items.push({ type: "thinking", id: "thinking" });
  return items;
}

/** Deixa só as mensagens. Os passos entram no fim de cada resposta, quando ela termina ou espera a pessoa. */
export function foldSteps(items: TimelineItem[], isBusy: boolean, changes: AnswerChanges[] = []): ConversationItem[] {
  const shown: ConversationItem[] = [];
  let steps: ToolActivity[] = [];
  /** O que a resposta atende. O servidor guarda as mudanças com o mesmo id. */
  let answerId: string | undefined;

  function endAnswer() {
    const last = steps.at(-1);
    const changed = changes.find(({ message_id }) => message_id === answerId);
    const ending: ConversationItem[] = [];
    if (last) ending.push({ type: "steps", id: `steps-${last.id}`, activities: steps });
    if (changed) ending.push({ type: "changes", id: `changes-${changed.message_id}`, changes: changed });
    // O pedido que espera a pessoa continua no fim da conversa.
    const end = shown.findLastIndex((item) => !isPending(item)) + 1;
    shown.splice(end, 0, ...ending);
    steps = [];
  }

  for (const item of items) {
    if (item.type === "toolActivity") {
      steps.push(item);
      if (item.attachments?.length) shown.push({ type: "files", id: `files-${item.id}`, files: item.attachments });
      continue;
    }
    if (item.type === "task" || (item.type === "message" && item.author === "user") || (item.type === "event" && item.isByUser)) {
      endAnswer();
      answerId = item.id;
    }
    shown.push(item);
  }
  const isWaitingForUser = shown.some(isPending);
  if (!isBusy || isWaitingForUser) endAnswer();
  else if (!items.some((item) => item.type === "thinking" || (item.type === "message" && item.isWriting))) shown.push({ type: "thinking", id: "thinking" });
  return shown;
}

function isPending(item: ConversationItem): boolean {
  return item.type === "approval" && item.approval.status === "pending";
}

/** A entrega abre um cartão, e o aviso de que o colega terminou só muda esse cartão. */
function addToHandoff(items: TimelineItem[], notice: Message, threads: Thread[]): boolean {
  const thread = threads.find(({ id }) => id === notice.linked_thread_id);
  if (!thread) return false;
  const previous = items.findLast((item) => item.type === "handoff" && item.handoff.threadId === thread.id);
  const last = previous?.type === "handoff" ? previous.handoff : undefined;
  if (notice.agent_id === thread.agent_id) return finishHandoff(items, thread.id, notice.status === "failed" ? "failed" : "finished");
  if (notice.status === "failed" || isHandingBack(items, thread.id)) return false;
  const handoff: Handoff = { authorId: notice.agent_id, threadId: thread.id, colleagueId: thread.agent_id, status: "running", isFollowUp: last !== undefined };
  items.push({ type: "handoff", id: notice.id, text: notice.content, handoff });
  return true;
}

/** Falso sem uma entrega em aberto, que pode estar em uma página ainda não carregada. */
function finishHandoff(items: TimelineItem[], threadId: string, status: "finished" | "failed"): boolean {
  const last = items.findLast((item) => item.type === "handoff" && item.handoff.threadId === threadId);
  if (last?.type !== "handoff" || last.handoff.status !== "running") return false;
  last.handoff.status = status;
  return true;
}

/** Quem devolve o trabalho a quem pediu não espera resposta, então não há progresso a mostrar. */
function isHandingBack(items: TimelineItem[], threadId: string): boolean {
  const last = items.findLast((item) => (item.type === "task" && item.originThreadId === threadId) || (item.type === "event" && item.linkedThreadId === threadId) || (item.type === "handoff" && item.handoff.threadId === threadId));
  return last?.type === "task" && !last.isAnswer;
}

/** Uma ferramenta em andamento tem o próprio sinal, e um pedido pendente espera a pessoa, não o agente. */
function isAlreadyShowingProgress(item: TimelineItem): boolean {
  return (item.type === "toolActivity" && item.status === "running") || (item.type === "approval" && item.approval.status === "pending");
}

/** Os modelos podem repetir o id de uma chamada, então o resultado pertence à última. */
function finishToolActivity(items: TimelineItem[], result: Message) {
  const activity = items.findLast((item) => item.type === "toolActivity" && item.id === `tool-${result.tool_call_id}`);
  if (activity?.type !== "toolActivity") {
    const request = items.findLast((item) => item.type === "approval" && item.approval.tool_call_id === result.tool_call_id);
    if (request?.type === "approval") request.attachments = result.attachments;
    return;
  }
  activity.id = result.id;
  activity.status = result.status === "complete" ? "complete" : "failed";
  activity.output = result.content;
  activity.attachments = result.attachments;
}
