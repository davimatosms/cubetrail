import { NavLink } from "react-router";
import type { Agent } from "../domain/agent";
import { findPendingApproval, summarizeConversation, type Conversation } from "../domain/conversation";
import { buildConversationPath } from "../routes";
import { Mascot } from "../shared/mascot/Mascot";
import { formatActivityTime } from "../shared/time/formatActivityTime";

interface AgentLinkProps {
  agent: Agent;
  conversation: Conversation | undefined;
}

export function AgentLink({ agent, conversation }: AgentLinkProps) {
  const summary = conversation && summarizeConversation(conversation);
  const isWaitingForUser = conversation !== undefined && findPendingApproval(conversation) !== undefined;

  return (
    <NavLink
      to={buildConversationPath(agent.id)}
      className={({ isActive }) => `flex h-15 items-center gap-3 rounded-2xl px-2.5 max-md:justify-center max-md:px-0 ${isActive ? "bg-selected" : "hover:bg-panel"}`}
    >
      <span className="relative">
        <Mascot agent={agent} size={38} />
        {isWaitingForUser && (
          <span className="absolute -top-1 -right-1 size-3 rounded-full border-2 border-canvas bg-attention">
            <span className="sr-only">Esperando sua resposta</span>
          </span>
        )}
      </span>
      <span className="min-w-0 flex-1 max-md:sr-only">
        <span className="flex items-baseline justify-between gap-2">
          <span className="font-semibold">{agent.name}</span>
          {summary && <span className="text-xs text-ink-muted">{formatActivityTime(summary.lastActivityAt, new Date())}</span>}
        </span>
        {summary && <span className="block truncate text-xs text-ink-muted">{summary.preview}</span>}
      </span>
    </NavLink>
  );
}
