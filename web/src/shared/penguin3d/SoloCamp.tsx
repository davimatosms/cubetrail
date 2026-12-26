import { useEffect, useState } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { useHasMotion } from "../motion/useHasMotion";
import { CampFrame } from "./CampFrame";
import { useCampScene } from "./useCampScene";

const ID = "solo";
const GREETING_MS = 700;

interface SoloCampProps {
  agent: Pick<Agent, "color" | "accessory">;
  state: AgentState;
  /** Acena primeiro e só depois passa para `state`, com o movimento da troca. */
  isArriving?: boolean;
}

/** Um pinguim no acampamento. Decorativo: o texto da tela diz o mesmo. */
export function SoloCamp({ agent, state, isArriving = false }: SoloCampProps) {
  const { frameRef, spots, isUnavailable, showState } = useCampScene([{ id: ID, color: agent.color, accessory: agent.accessory }]);
  const hasMotion = useHasMotion();
  const [hasGreeted, setHasGreeted] = useState(false);
  const isReady = spots.length > 0;
  const shown = isArriving && hasMotion && !hasGreeted && !isUnavailable ? "waiting" : state;

  useEffect(() => {
    if (!isReady) return;
    const timer = setTimeout(() => setHasGreeted(true), GREETING_MS);
    return () => clearTimeout(timer);
  }, [isReady]);
  useEffect(() => showState(ID, shown), [showState, shown]);

  return (
    <CampFrame frameRef={frameRef} isFlat={isUnavailable}>
      {isUnavailable && (
        <div className="relative flex justify-center p-10">
          <Mascot agent={agent} size={130} state={state} />
        </div>
      )}
    </CampFrame>
  );
}
