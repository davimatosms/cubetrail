import { Pin } from "lucide-react";
import { NavLink } from "react-router";
import { useAgentState } from "../api/useAgentState";
import type { Agent } from "../domain/agent";
import { describePreview, type Thread } from "../domain/conversation";
import { WORK_DESCRIPTIONS } from "../domain/toolActivity";
import { buildAgentPath } from "../routes";
import { AgentAvatar } from "../shared/penguin3d/AgentAvatar";
import { formatActivityTime } from "../shared/time/formatActivityTime";

interface AgentLinkProps {
  agent: Agent;
  latestThread: Thread | undefined;
  isWaitingForUser: boolean;
  isUnread: boolean;
  /** Quem passou a tarefa que a pessoa ainda não viu. */
  newTaskFrom: string | undefined;
}

export function AgentLink({ agent, latestThread, isWaitingForUser, isUnread, newTaskFrom }: AgentLinkProps) {
  const { state, work } = useAgentState(latestThread, isWaitingForUser);
  return (
    <NavLink
      to={buildAgentPath(agent.id)}
      className={({ isActive }) => `flex h-15 items-center gap-3 rounded-card px-2.5 max-md:justify-center max-md:px-0 ${agent.hidden && !isWaitingForUser ? "opacity-60" : ""} ${isActive ? "bg-selected" : "hover:bg-panel"}`}
    >
      <span className="relative">
        <AgentAvatar agent={agent} size={38} state={state} isCalm />
        {isWaitingForUser && (
          <span className="absolute -top-1 -right-1 size-3 rounded-full border-2 border-canvas bg-attention" />
        )}
      </span>
      <span className="min-w-0 flex-1 max-md:sr-only">
        <span className="flex items-baseline justify-between gap-2">
          <span className="flex min-w-0 items-center gap-1.5">
            <span className="truncate font-semibold">{agent.name}</span>
            {agent.pinned && <Pin size={12} role="img" aria-label="Pinned" className="shrink-0 text-ink-muted" />}
          </span>
          {latestThread && <span className="shrink-0 text-label text-ink-muted group-focus-within:invisible group-hover:invisible pointer-coarse:invisible">{formatActivityTime(new Date(latestThread.updated_at), new Date())}</span>}
        </span>
        <span className={`flex items-center gap-2 text-label ${isWaitingForUser ? "font-semibold text-attention" : isUnread ? "font-semibold text-ink" : "text-ink-muted"}`}>
          <span className="min-w-0 flex-1 truncate">
            {isWaitingForUser ? "Needs you" : newTaskFrom ? `New task from ${newTaskFrom}` : work ? WORK_DESCRIPTIONS[work] : state === "thinking" ? "Thinking…" : state === "working" ? "Working…" : latestThread ? describePreview(latestThread) : agent.role}
          </span>
          {isUnread && <span role="img" aria-label="New" className="size-2.5 shrink-0 rounded-full bg-news" />}
        </span>
      </span>
    </NavLink>
  );
}
