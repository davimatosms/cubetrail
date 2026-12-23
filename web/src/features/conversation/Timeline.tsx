import { useEffect, useRef } from "react";
import type { Agent } from "../../domain/agent";
import type { ApprovalDecision, TimelineItem } from "../../domain/conversation";
import { TimelineEntry } from "./TimelineEntry";

interface TimelineProps {
  agent: Agent;
  items: TimelineItem[];
  onDecideApproval: (approvalId: string, decision: ApprovalDecision) => void;
  onOpenFileChange: () => void;
}

export function Timeline({ agent, items, onDecideApproval, onOpenFileChange }: TimelineProps) {
  const scrollAreaRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const scrollArea = scrollAreaRef.current;
    if (scrollArea) scrollArea.scrollTop = scrollArea.scrollHeight;
  }, [items.length]);

  return (
    <div ref={scrollAreaRef} className="min-h-0 flex-1 overflow-y-auto px-4 py-2">
      <ol role="log" aria-label={`Conversa com ${agent.name}`} className="flex flex-col gap-3">
        {items.map((item) => (
          <li key={item.id} className="flex flex-col">
            <TimelineEntry item={item} agentColor={agent.color} onDecideApproval={onDecideApproval} onOpenFileChange={onOpenFileChange} />
          </li>
        ))}
      </ol>
    </div>
  );
}
