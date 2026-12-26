import { useEffect, useRef, useState } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { useHasMotion } from "../motion/useHasMotion";
import { playScene } from "./playScene";
import type { PortraitScene } from "./portrait";

const WIDTH_RATIO = 0.98;
const CELEBRATION_MS = 1600;

interface Penguin3DProps {
  agent: Pick<Agent, "color" | "accessory">;
  state: AgentState;
  height: number;
  /** Olha para o cursor e comemora cada troca de cor ou acessório. */
  isPlayful?: boolean;
}

/** O pinguim de corpo inteiro. Decorativo, como o `Mascot`, que fica no lugar dele quando não há 3D. */
export function Penguin3D({ agent: { color, accessory }, state, height, isPlayful = false }: Penguin3DProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const portraitRef = useRef<PortraitScene>(undefined);
  const stateRef = useRef(state);
  const lookRef = useRef({ color, accessory });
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
        const portrait = createPortrait(lookRef.current, stateRef.current, width, height);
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
  }, [width, height, hasMotion]);

  // Cor e acessório trocam no mesmo desenho, sem a tela piscar.
  useEffect(() => {
    if (lookRef.current.color === color && lookRef.current.accessory === accessory) return;
    lookRef.current = { color, accessory };
    const portrait = portraitRef.current;
    portrait?.setAgent(lookRef.current, stateRef.current);
    if (!hasMotion) portrait?.draw(0, Infinity);
    if (!hasMotion || !isPlayful) return;
    portrait?.setState("done");
    const timer = setTimeout(() => portraitRef.current?.setState(stateRef.current), CELEBRATION_MS);
    return () => clearTimeout(timer);
  }, [color, accessory, hasMotion, isPlayful]);

  useEffect(() => {
    if (!isPlayful || !hasMotion) return;
    const look = ({ clientX, clientY }: PointerEvent) => {
      const box = frameRef.current?.getBoundingClientRect();
      if (!box) return;
      portraitRef.current?.lookAt({ x: findDirection(clientX, box.left + box.width / 2), y: -findDirection(clientY, box.top + box.height / 2) });
    };
    const rest = () => portraitRef.current?.lookAt(undefined);
    window.addEventListener("pointermove", look);
    document.documentElement.addEventListener("pointerleave", rest);
    return () => {
      window.removeEventListener("pointermove", look);
      document.documentElement.removeEventListener("pointerleave", rest);
      rest();
    };
  }, [isPlayful, hasMotion]);

  // O estado muda no mesmo desenho, para a pose passar de uma à outra.
  useEffect(() => {
    stateRef.current = state;
    portraitRef.current?.setState(state);
    if (!hasMotion) portraitRef.current?.draw(0, Infinity);
  }, [state, hasMotion]);

  if (isUnavailable) return <Mascot agent={{ color, accessory }} size={Math.round(height * 0.6)} state={state} />;
  return <div ref={frameRef} aria-hidden="true" className="shrink-0" style={{ width, height }} />;
}

const FULL_TURN_PX = 400;

function findDirection(pointer: number, center: number): number {
  return Math.max(-1, Math.min(1, (pointer - center) / FULL_TURN_PX));
}
