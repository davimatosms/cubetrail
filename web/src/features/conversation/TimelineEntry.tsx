import { Check } from "lucide-react";
import type { AgentColor } from "../../domain/agent";
import type { ApprovalDecision, TimelineItem } from "../../domain/conversation";
import { ApprovalCard } from "./ApprovalCard";
import { MessageBubble } from "./MessageBubble";

interface TimelineEntryProps {
  item: TimelineItem;
  agentColor: AgentColor;
  onDecideApproval: (approvalId: string, decision: ApprovalDecision) => void;
  onOpenFileChange: () => void;
}

export function TimelineEntry({ item, agentColor, onDecideApproval, onOpenFileChange }: TimelineEntryProps) {
  switch (item.type) {
    case "message":
      return <MessageBubble message={item} agentColor={agentColor} />;
    case "event":
      return <p className="py-1 text-center text-xs text-ink-muted">{item.text}</p>;
    case "toolActivity":
      return (
        <p className="flex items-center gap-2 px-4 text-[13px] text-ink-muted">
          <Check size={16} aria-hidden="true" className="text-success" />
          {item.text}
        </p>
      );
    case "approval":
      return <ApprovalCard approval={item} onDecide={(decision) => onDecideApproval(item.id, decision)} onOpenFileChange={onOpenFileChange} />;
  }
}
