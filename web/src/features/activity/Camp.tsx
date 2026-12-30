import { useEffect } from "react";
import { Link } from "react-router";
import { usePendingApprovals, useThreads } from "../../api/conversations";
import { useAgentState } from "../../api/useAgentState";
import type { Agent } from "../../domain/agent";
import { STATE_DESCRIPTIONS, type AgentState } from "../../domain/agentState";
import { chooseCampTeam } from "../../domain/camp";
import { findThreadsOfAgent, type Thread } from "../../domain/conversation";
import { WORK_DESCRIPTIONS } from "../../domain/toolActivity";
import { buildAgentPath, buildThreadPath } from "../../routes";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import type { CampSpot } from "../../shared/penguin3d/camp";
import { CampFrame } from "../../shared/penguin3d/CampFrame";
import { useCampScene } from "../../shared/penguin3d/useCampScene";

const LABEL_HEIGHT = 36;

/** A equipe em volta da fogueira, cada um no seu estado. */
export function Camp({ agents }: { agents: Agent[] }) {
  const { data: threads = [] } = useThreads();
  const { data: approvals = [] } = usePendingApprovals();
  const waitingThreads = threads.filter(({ id }) => approvals.some(({ thread_id }) => thread_id === id));
  const { team, leftOut } = chooseCampTeam(agents, new Set(waitingThreads.map(({ agent_id }) => agent_id)));
  const { frameRef, spots, isUnavailable, showState } = useCampScene(team);
  if (team.length === 0) return null;

  const isTwoRows = team.length > 6;
  return (
    <section aria-label="Camp" className="mb-7">
      <CampFrame frameRef={frameRef} hasTwoRows={isTwoRows} isFlat={isUnavailable}>
        <ul className={isUnavailable ? "relative flex flex-wrap justify-center gap-x-3 gap-y-5 p-6" : ""}>
          {team.map((agent) => (
            <CampPlace
              key={agent.id}
              agent={agent}
              latestThread={findThreadsOfAgent(threads, agent.id)[0]}
              waitingThread={findThreadsOfAgent(waitingThreads, agent.id)[0]}
              isFlat={isUnavailable}
              isSmall={isTwoRows}
              spot={spots.find(({ id }) => id === agent.id)}
              width={`${100 / Math.max(isTwoRows ? 6 : 4.4, (isTwoRows ? Math.ceil(team.length / 2) : team.length) + 0.35)}%`}
              onState={showState}
            />
          ))}
        </ul>
      </CampFrame>
      {leftOut > 0 && <p className="mt-2 text-detail text-ink-muted">{leftOut} more in the list of agents</p>}
    </section>
  );
}

interface CampPlaceProps {
  agent: Agent;
  latestThread: Thread | undefined;
  waitingThread: Thread | undefined;
  isFlat: boolean;
  isSmall: boolean;
  spot: CampSpot | undefined;
  width: string;
  onState: (agentId: string, state: AgentState) => void;
}

function CampPlace({ agent, latestThread, waitingThread, isFlat, isSmall, spot, width, onState }: CampPlaceProps) {
  const { state, work } = useAgentState(latestThread, waitingThread !== undefined);
  useEffect(() => onState(agent.id, state), [onState, agent.id, state]);

  const place = spot && { left: spot.x, top: spot.head, height: spot.feet - spot.head + LABEL_HEIGHT, width };
  return (
    <li>
      <Link
        to={waitingThread ? buildThreadPath(agent.id, waitingThread.id) : buildAgentPath(agent.id)}
        title={agent.name}
        style={isFlat ? undefined : place}
        className={`flex flex-col items-center justify-end rounded-card text-center text-label leading-4 text-white hover:bg-white/8 ${isFlat ? "w-28 gap-1 p-2" : `absolute -translate-x-1/2 ${place ? "" : "opacity-0"}`}`}
      >
        {isFlat && <AgentAvatar agent={agent} size={64} state={state} isCalm />}
        <span className={`max-w-full truncate px-0.5 ${isSmall ? "text-label" : "text-detail"} font-semibold text-shadow-scene`}>{agent.name}</span>
        <span className={`max-w-full truncate rounded-small px-1 ${isSmall ? "text-label" : ""} ${state === "waiting" ? "bg-attention font-semibold text-canvas" : "text-shadow-scene"}`}>{work ? WORK_DESCRIPTIONS[work] : STATE_DESCRIPTIONS[state]}</span>
      </Link>
    </li>
  );
}
