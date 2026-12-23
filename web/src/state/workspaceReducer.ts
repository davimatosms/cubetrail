import type { ApprovalDecision, Conversation, TimelineItem } from "../domain/conversation";
import type { Workspace } from "../domain/workspace";

export type WorkspaceAction =
  | { type: "userMessageSent"; agentId: string; messageId: string; text: string; sentAt: Date }
  | { type: "approvalDecided"; agentId: string; approvalId: string; decision: ApprovalDecision };

export function workspaceReducer(workspace: Workspace, action: WorkspaceAction): Workspace {
  switch (action.type) {
    case "userMessageSent": {
      const text = action.text.trim();
      if (!text) return workspace;
      return updateTimeline(workspace, action.agentId, (timeline) => [
        ...timeline,
        { id: action.messageId, type: "message", author: "user", text, createdAt: action.sentAt },
      ]);
    }
    case "approvalDecided":
      return updateTimeline(workspace, action.agentId, (timeline) =>
        timeline.map((item) => decidePendingApproval(item, action.approvalId, action.decision)),
      );
  }
}

/** Uma decisão é final: aprovações já respondidas não mudam. */
function decidePendingApproval(item: TimelineItem, approvalId: string, decision: ApprovalDecision): TimelineItem {
  const isTarget = item.type === "approval" && item.id === approvalId && item.status === "pending";
  return isTarget ? { ...item, status: decision } : item;
}

function updateTimeline(workspace: Workspace, agentId: string, update: (timeline: TimelineItem[]) => TimelineItem[]): Workspace {
  const updateConversation = (conversation: Conversation): Conversation =>
    conversation.agentId === agentId ? { ...conversation, timeline: update(conversation.timeline) } : conversation;
  return { ...workspace, conversations: workspace.conversations.map(updateConversation) };
}
