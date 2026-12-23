import { NavLink } from "react-router";
import type { Agent } from "../domain/agent";
import { describePreview, type Thread } from "../domain/conversation";
import { buildAgentPath } from "../routes";
import { Mascot } from "../shared/mascot/Mascot";
import { formatActivityTime } from "../shared/time/formatActivityTime";

interface AgentLinkProps {
  agent: Agent;
  latestThread: Thread | undefined;
  isWaitingForUser: boolean;
}

export function AgentLink({ agent, latestThread, isWaitingForUser }: AgentLinkProps) {
  return (
    <NavLink
      to={buildAgentPath(agent.id)}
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
          <span className="truncate font-semibold">{agent.name}</span>
          {latestThread && <span className="shrink-0 text-xs text-ink-muted">{formatActivityTime(new Date(latestThread.updated_at), new Date())}</span>}
        </span>
        <span className="block truncate text-xs text-ink-muted">
          {latestThread?.busy ? "Trabalhando…" : latestThread ? describePreview(latestThread) : agent.role}
        </span>
      </span>
    </NavLink>
  );
}
