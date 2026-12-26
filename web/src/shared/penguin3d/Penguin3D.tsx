import { useEffect, useRef, useState } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { useHasMotion } from "../motion/useHasMotion";
import { playScene } from "./playScene";
import type { PortraitScene } from "./portrait";

const WIDTH_RATIO = 0.98;

interface Penguin3DProps {
  agent: Pick<Agent, "color" | "accessory">;
  state: AgentState;
  height: number;
}

/** O pinguim de corpo inteiro. Decorativo, como o `Mascot`, que fica no lugar dele quando não há 3D. */
export function Penguin3D({ agent: { color, accessory }, state, height }: Penguin3DProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const portraitRef = useRef<PortraitScene>(undefined);
  const stateRef = useRef(state);
  const [isUnavailable, setIsUnavailable] = useState(false);
  const hasMotion = useHasMotion();
  const width = Math.round(height * WIDTH_RATIO);

  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) return;
    let isGone = false;
    let stop = () => {};
    // Baixa o 3D só aqui, para o resto do app abrir leve.
    import("./portrait")
      .then(({ createPortrait }) => {
        if (isGone) return;
        const portrait = createPortrait({ color, accessory }, stateRef.current, width, height);
        portraitRef.current = portrait;
        portrait.draw(0, Infinity);
        frame.replaceChildren(portrait.canvas);
        if (hasMotion) stop = playScene(portrait);
      })
      .catch((error: unknown) => {
        console.warn("3D is not available", error);
        if (!isGone) setIsUnavailable(true);
      });
    return () => {
      isGone = true;
      stop();
      portraitRef.current?.dispose();
      portraitRef.current = undefined;
    };
  }, [color, accessory, width, height, hasMotion]);

  // O estado muda no mesmo desenho, para a pose passar de uma à outra.
  useEffect(() => {
    stateRef.current = state;
    portraitRef.current?.setState(state);
    if (!hasMotion) portraitRef.current?.draw(0, Infinity);
  }, [state, hasMotion]);

  if (isUnavailable) return <Mascot agent={{ color, accessory }} size={Math.round(height * 0.6)} state={state} />;
  return <div ref={frameRef} aria-hidden="true" className="shrink-0" style={{ width, height }} />;
}
