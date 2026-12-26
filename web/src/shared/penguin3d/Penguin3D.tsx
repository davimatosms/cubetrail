import { useEffect, useRef, useState } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { useHasMotion } from "../motion/useHasMotion";
import type { Portrait } from "./portrait";

const FRAME_MS = 1000 / 30;
const WIDTH_RATIO = 0.98;

interface Penguin3DProps {
  agent: Pick<Agent, "color" | "accessory">;
  state: AgentState;
  height: number;
}

/** O pinguim de corpo inteiro. Decorativo, como o `Mascot`, que fica no lugar dele quando não há 3D. */
export function Penguin3D({ agent: { color, accessory }, state, height }: Penguin3DProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const [isUnavailable, setIsUnavailable] = useState(false);
  const hasMotion = useHasMotion();
  const width = Math.round(height * WIDTH_RATIO);

  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) return;
    let isGone = false;
    let portrait: Portrait | undefined;
    let stop = () => {};
    // Baixa o 3D só aqui, para o resto do app abrir leve.
    import("./portrait")
      .then(({ createPortrait }) => {
        if (isGone) return;
        portrait = createPortrait({ color, accessory }, state, width, height);
        portrait.draw(0, Infinity);
        frame.replaceChildren(portrait.canvas);
        if (hasMotion) stop = play(portrait);
      })
      .catch((error: unknown) => {
        console.warn("3D is not available", error);
        if (!isGone) setIsUnavailable(true);
      });
    return () => {
      isGone = true;
      stop();
      portrait?.dispose();
    };
  }, [color, accessory, state, width, height, hasMotion]);

  if (isUnavailable) return <Mascot agent={{ color, accessory }} size={Math.round(height * 0.6)} state={state} />;
  return <div ref={frameRef} aria-hidden="true" className="shrink-0" style={{ width, height }} />;
}

/** O navegador já para de chamar quando a janela está escondida. */
function play(portrait: Portrait): () => void {
  const start = performance.now();
  let last = start;
  const next = (now: number) => {
    request = requestAnimationFrame(next);
    // Uma folga, porque a tela nem sempre atualiza em múltiplos exatos do intervalo.
    if (now - last < FRAME_MS - 2) return;
    portrait.draw((now - start) / 1000, Math.min(0.1, (now - last) / 1000));
    last = now;
  };
  let request = requestAnimationFrame(next);
  return () => cancelAnimationFrame(request);
}
