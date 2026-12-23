import type { Agent } from "../../domain/agent";
import type { TimelineItem } from "../../domain/timeline";
import { formatDay } from "../../shared/time/formatActivityTime";
import { MessageBubble } from "./MessageBubble";
import { ToolActivityLine } from "./ToolActivityLine";

interface TimelineEntryProps {
  item: TimelineItem;
  owner: Agent;
  agents: Agent[];
}

export function TimelineEntry({ item, owner, agents }: TimelineEntryProps) {
  switch (item.type) {
    case "day":
      return <p className="self-center text-xs text-ink-muted">{formatDay(item.date, new Date())}</p>;
    case "message": {
      const isGuest = item.author === "agent" && item.agentId !== owner.id;
      const authorName = isGuest ? (agents.find(({ id }) => id === item.agentId)?.name ?? "Outro agente") : undefined;
      return <MessageBubble author={item.author} text={item.text} authorName={authorName} agentColor={owner.color} isInterrupted={item.isInterrupted} />;
    }
    case "event":
      return <p className={`self-center text-center text-[13px] wrap-anywhere ${item.isFailure ? "text-danger" : "text-ink-muted"}`}>{item.text}</p>;
    case "toolActivity":
      return <ToolActivityLine text={item.text} status={item.status} output={item.output} />;
    case "approval":
      return null;
  }
}
