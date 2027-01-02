import { useEffect, useRef } from "react";
import type { Appearance } from "../../domain/agent";
import { buildAppearanceKey } from "../../domain/look";
import type { PictureView } from "./avatar";

const PICTURE_PX = 256;

// Uma imagem por vez, com uma pausa entre elas, para a tela responder enquanto a lista aparece.
let queue: Promise<unknown> = Promise.resolve();

/** Uma foto do pinguim. Decorativa: o nome vem em texto ao lado. Sem 3D, fica só o fundo. */
export function PenguinPicture({ agent, view }: { agent: Appearance; view: PictureView }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const agentRef = useRef(agent);
  const key = buildAppearanceKey(agent);

  useEffect(() => {
    agentRef.current = agent;
  });

  useEffect(() => {
    let isGone = false;
    const draw = async () => {
      if (isGone) return;
      const { findStill } = await import("./avatar");
      const context = canvasRef.current?.getContext("2d");
      if (isGone || !context) return;
      const picture = findStill(agentRef.current, "idle", view);
      context.clearRect(0, 0, PICTURE_PX, PICTURE_PX);
      context.drawImage(picture, 0, 0, PICTURE_PX, PICTURE_PX);
      await new Promise((resolve) => setTimeout(resolve));
    };
    queue = queue.then(draw).catch((error: unknown) => console.warn("3D is not available", error));
    return () => {
      isGone = true;
    };
  }, [key, view]);

  return <canvas ref={canvasRef} width={PICTURE_PX} height={PICTURE_PX} aria-hidden="true" className="block aspect-square w-full bg-bubble" />;
}
