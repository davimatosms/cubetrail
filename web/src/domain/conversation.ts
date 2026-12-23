import type { FileChange } from "./fileChange";

export type ApprovalDecision = "approved" | "rejected";
export type ApprovalStatus = "pending" | ApprovalDecision;

interface TimelineItemBase {
  id: string;
  createdAt: Date;
}

export interface MessageItem extends TimelineItemBase {
  type: "message";
  author: "user" | "agent";
  text: string;
}

/** Algo que aconteceu na conversa, como a passagem de uma tarefa entre agentes. */
export interface EventItem extends TimelineItemBase {
  type: "event";
  text: string;
}

export interface ToolActivityItem extends TimelineItemBase {
  type: "toolActivity";
  text: string;
}

export interface ApprovalItem extends TimelineItemBase {
  type: "approval";
  question: string;
  status: ApprovalStatus;
  fileChange: FileChange;
}

export type TimelineItem = MessageItem | EventItem | ToolActivityItem | ApprovalItem;

export interface Conversation {
  agentId: string;
  timeline: TimelineItem[];
}

export interface ConversationSummary {
  preview: string;
  lastActivityAt: Date;
}

export function findPendingApproval(conversation: Conversation): ApprovalItem | undefined {
  return conversation.timeline.find((item): item is ApprovalItem => item.type === "approval" && item.status === "pending");
}

export function findLatestApproval(conversation: Conversation): ApprovalItem | undefined {
  return conversation.timeline.findLast((item): item is ApprovalItem => item.type === "approval");
}

export function summarizeConversation(conversation: Conversation): ConversationSummary | undefined {
  const lastItem = conversation.timeline.at(-1);
  if (!lastItem) return undefined;
  return { preview: getPreviewText(lastItem), lastActivityAt: lastItem.createdAt };
}

function getPreviewText(item: TimelineItem): string {
  if (item.type === "approval") return item.question;
  if (item.type === "message" && item.author === "user") return `Você: ${item.text}`;
  return item.text;
}
