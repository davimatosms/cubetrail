import { useCallback, useRef } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { MASCOT_COLORS } from "../mascot/mascotArtwork";
import { useHasMotion } from "../motion/useHasMotion";
import { usePenguinScene } from "./usePenguinScene";

interface AgentAvatarProps {
  agent: Pick<Agent, "color" | "accessory">;
  size: number;
  /** Sem estado, o avatar é um retrato parado. */
  state?: AgentState;
  /** Mostra a pose, mas só mexe os olhos. Para listas, onde vários avatares aparecem juntos. */
  isCalm?: boolean;
}

/** Decorativo: o nome e o estado do agente sempre aparecem em texto ao lado. */
export function AgentAvatar({ agent, size, state, isCalm = false }: AgentAvatarProps) {
  const frameRef = useRef<HTMLSpanElement>(null);
  const hasSystemMotion = useHasMotion();
  const hasMotion = state !== undefined && hasSystemMotion;
  const load = useCallback(
    (look: typeof agent, first: AgentState) => import("./avatar").then(({ createAvatar, createStillAvatar }) => (hasMotion ? createAvatar(look, first, size, isCalm) : createStillAvatar(look, first, size))),
    [size, isCalm, hasMotion],
  );
  const { isUnavailable } = usePenguinScene(frameRef, { agent, state: state ?? "idle", hasMotion, isPlayful: !isCalm, load });

  if (isUnavailable) return <Mascot agent={agent} size={size} state={state} isCalm={isCalm} />;
  return <span ref={frameRef} aria-hidden="true" data-state={state} className="agent-avatar block shrink-0 overflow-hidden rounded-full" style={{ width: size, height: size, background: MASCOT_COLORS[agent.color].light }} />;
}
