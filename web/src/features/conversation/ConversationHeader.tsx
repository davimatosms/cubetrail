import { Link } from "react-router";
import type { Agent } from "../../domain/agent";
import { STATE_DESCRIPTIONS, type AgentState } from "../../domain/agentState";
import { WORK_DESCRIPTIONS, type WorkKind } from "../../domain/toolActivity";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { WorkBadge } from "../../shared/mascot/WorkBadge";
import { buildEditAgentPath } from "../../routes";

export function ConversationHeader({ agent, state, work }: { agent: Agent; state: AgentState; work?: WorkKind }) {
  return (
    <header className="flex flex-col items-center px-4 pb-3 text-center">
      <div className="relative">
        <AgentAvatar agent={agent} size={96} state={state} />
        {work && (
          <span className="absolute -right-3 -bottom-2">
            <WorkBadge key={work} kind={work} size={38} />
          </span>
        )}
      </div>
      <h1 className="mt-2 text-title font-semibold">{agent.name}</h1>
      <p role="status" className={`text-detail ${state === "waiting" ? "font-medium text-attention" : "text-ink-muted"}`}>
        {work ? WORK_DESCRIPTIONS[work] : state === "idle" ? agent.role : state === "waiting" ? "Waiting for your answer" : STATE_DESCRIPTIONS[state]}
      </p>
      {agent.full_access && (
        <Link to={buildEditAgentPath(agent.id)} className="mt-1 text-detail text-attention underline-offset-2 hover:underline">
          Full access is on
        </Link>
      )}
    </header>
  );
}
