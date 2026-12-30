import { useCallback, useRef } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { useHasMotion } from "../motion/useHasMotion";
import { usePenguinScene } from "./usePenguinScene";

const WIDTH_RATIO = 0.98;

interface Penguin3DProps {
  agent: Pick<Agent, "color" | "accessory">;
  state: AgentState;
  height: number;
  /** Olha para o cursor e comemora cada troca de cor ou acessório. */
  isPlayful?: boolean;
}

/** O pinguim de corpo inteiro. Decorativo, como o `Mascot`, que fica no lugar dele quando não há 3D. */
export function Penguin3D({ agent, state, height, isPlayful = false }: Penguin3DProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const width = Math.round(height * WIDTH_RATIO);
  // Baixa o 3D só aqui, para o resto do app abrir leve.
  const load = useCallback((look: typeof agent, first: AgentState) => import("./portrait").then(({ createPortrait }) => createPortrait(look, first, width, height)), [width, height]);
  const { isUnavailable } = usePenguinScene(frameRef, { agent, state, hasMotion: useHasMotion(), isPlayful, load });

  if (isUnavailable) return <Mascot agent={agent} size={Math.round(height * 0.6)} state={state} />;
  return <div ref={frameRef} aria-hidden="true" className="shrink-0" style={{ width, height }} />;
}
