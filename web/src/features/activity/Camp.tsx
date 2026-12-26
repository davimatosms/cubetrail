import { useCallback, useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { usePendingApprovals, useThreads } from "../../api/conversations";
import { useAgentState } from "../../api/useAgentState";
import type { Agent } from "../../domain/agent";
import { STATE_DESCRIPTIONS, type AgentState } from "../../domain/agentState";
import { chooseCampTeam } from "../../domain/camp";
import { findThreadsOfAgent, type Thread } from "../../domain/conversation";
import { WORK_DESCRIPTIONS } from "../../domain/toolActivity";
import { buildAgentPath, buildThreadPath } from "../../routes";
import { Mascot } from "../../shared/mascot/Mascot";
import { useHasMotion } from "../../shared/motion/useHasMotion";
import type { CampMember, CampScene, CampSpot } from "../../shared/penguin3d/camp";
import { playScene } from "../../shared/penguin3d/playScene";

const ONE_ROW = { aspectRatio: "680 / 264", minHeight: 210, maxHeight: 340 };
const TWO_ROWS = { aspectRatio: "680 / 330", minHeight: 300, maxHeight: 480 };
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
      <div className="relative w-full overflow-hidden rounded-[20px] bg-linear-to-b from-[#0b1230] to-[#3a4f92]" style={isUnavailable ? undefined : isTwoRows ? TWO_ROWS : ONE_ROW}>
        <div ref={frameRef} aria-hidden="true" className="absolute inset-0" />
        <div aria-hidden="true" className="absolute inset-x-0 bottom-0 h-2/5 bg-linear-to-t from-[#0e163e]/80 to-transparent" />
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
      </div>
      {leftOut > 0 && <p className="mt-2 text-[13px] text-ink-muted">{leftOut} more in the list of agents</p>}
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
        className={`flex flex-col items-center justify-end rounded-2xl text-center text-xs leading-4 text-white hover:bg-white/8 ${isFlat ? "w-28 gap-1 p-2" : `absolute -translate-x-1/2 ${place ? "" : "opacity-0"}`}`}
      >
        {isFlat && <Mascot agent={agent} size={64} state={state} isCalm />}
        <span className={`max-w-full truncate px-0.5 ${isSmall ? "text-xs" : "text-[13px]"} font-semibold text-shadow-[0_1px_4px_#0e163e]`}>{agent.name}</span>
        <span className={`max-w-full truncate rounded-lg px-1 ${isSmall ? "text-[11px]" : ""} ${state === "waiting" ? "bg-attention font-semibold text-canvas" : "text-shadow-[0_1px_4px_#0e163e]"}`}>{work ? WORK_DESCRIPTIONS[work] : STATE_DESCRIPTIONS[state]}</span>
      </Link>
    </li>
  );
}

function useCampScene(team: Agent[]) {
  const frameRef = useRef<HTMLDivElement>(null);
  const sceneRef = useRef<CampScene>(undefined);
  const statesRef = useRef(new Map<string, AgentState>());
  const [spots, setSpots] = useState<CampSpot[]>([]);
  const [isUnavailable, setIsUnavailable] = useState(false);
  const hasMotion = useHasMotion();
  // Só refaz a cena quando muda quem está nela, não a cada mensagem que chega.
  const members = JSON.stringify(team.map(({ id, color, accessory }): CampMember => ({ id, color, accessory })));

  useEffect(() => {
    const frame = frameRef.current;
    const present = JSON.parse(members) as CampMember[];
    if (!frame || present.length === 0) return;
    let isGone = false;
    let stop = () => {};
    // Baixa o 3D só aqui, para o resto do app abrir leve.
    import("../../shared/penguin3d/camp")
      .then(({ createCamp }) => {
        if (isGone) return;
        const scene = createCamp(present, (id) => statesRef.current.get(id) ?? "idle", frame.clientWidth, frame.clientHeight);
        sceneRef.current = scene;
        frame.replaceChildren(scene.canvas);
        const observer = new ResizeObserver(() => {
          if (frame.clientWidth === 0) return;
          setSpots(scene.resize(frame.clientWidth, frame.clientHeight));
          scene.draw(0, Infinity);
        });
        observer.observe(frame);
        const pause = hasMotion ? playScene(scene) : () => {};
        stop = () => {
          observer.disconnect();
          pause();
          sceneRef.current = undefined;
          scene.dispose();
        };
      })
      .catch((error: unknown) => {
        console.warn("3D is not available", error);
        if (!isGone) setIsUnavailable(true);
      });
    return () => {
      isGone = true;
      stop();
    };
  }, [members, hasMotion]);

  const showState = useCallback(
    (agentId: string, state: AgentState) => {
      statesRef.current.set(agentId, state);
      sceneRef.current?.setState(agentId, state);
      if (!hasMotion) sceneRef.current?.draw(0, Infinity);
    },
    [hasMotion],
  );
  return { frameRef, spots, isUnavailable, showState };
}
