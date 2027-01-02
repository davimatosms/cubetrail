import { useEffect, useRef, useState, type RefObject } from "react";
import type { Appearance } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { buildAppearanceKey } from "../../domain/look";
import { playScene } from "./playScene";
import type { PortraitScene } from "./portrait";

const CELEBRATION_MS = 1600;
const FULL_TURN_PX = 400;


interface PenguinSceneOptions {
  agent: Appearance;
  state: AgentState;
  hasMotion: boolean;
  /** Olha para o cursor e comemora cada troca de cor ou acessório. */
  isPlayful: boolean;
  /** Baixa o 3D e monta a cena. Outra função monta a cena de novo. */
  load: (agent: Appearance, state: AgentState) => Promise<PortraitScene>;
}

/** Mantém um pinguim 3D dentro do elemento da referência, no estado e na aparência atuais. */
export function usePenguinScene<E extends HTMLElement>(frameRef: RefObject<E | null>, { agent, state, hasMotion, isPlayful, load }: PenguinSceneOptions): { isUnavailable: boolean } {
  const sceneRef = useRef<PortraitScene>(undefined);
  const stateRef = useRef(state);
  const lookRef = useRef(agent);
  const key = buildAppearanceKey(agent);
  const [isUnavailable, setIsUnavailable] = useState(false);

  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) return;
    let isGone = false;
    let stop = () => {};
    const firstLook = lookRef.current;
    load(firstLook, stateRef.current)
      .then((scene) => {
        if (isGone) return scene.dispose();
        // O agente pode ter mudado enquanto o 3D era baixado.
        if (lookRef.current !== firstLook) scene.setAgent(lookRef.current, stateRef.current);
        scene.setState(stateRef.current);
        scene.draw(0, Infinity);
        // Só vale depois de desenhar: sem 3D, as trocas seguintes não podem tentar de novo.
        sceneRef.current = scene;
        frame.replaceChildren(scene.canvas);
        if (hasMotion) stop = playScene(scene);
      })
      .catch((error: unknown) => {
        console.warn("3D is not available", error);
        if (!isGone) setIsUnavailable(true);
      });
    return () => {
      isGone = true;
      stop();
      sceneRef.current?.dispose();
      sceneRef.current = undefined;
    };
  }, [frameRef, load, hasMotion]);

  // Cor e acessório trocam no mesmo desenho, sem a tela piscar.
  useEffect(() => {
    if (buildAppearanceKey(lookRef.current) === key) return;
    lookRef.current = agent;
    const scene = sceneRef.current;
    scene?.setAgent(lookRef.current, stateRef.current);
    if (!hasMotion) scene?.draw(0, Infinity);
    if (!hasMotion || !isPlayful) return;
    scene?.setState("done");
    const timer = setTimeout(() => sceneRef.current?.setState(stateRef.current), CELEBRATION_MS);
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `key` diz quando a aparência muda; o objeto é outro a cada vez.
  }, [key, hasMotion, isPlayful]);

  useEffect(() => {
    if (!isPlayful || !hasMotion) return;
    const look = ({ clientX, clientY }: PointerEvent) => {
      const box = frameRef.current?.getBoundingClientRect();
      if (!box) return;
      sceneRef.current?.lookAt({ x: findDirection(clientX, box.left + box.width / 2), y: -findDirection(clientY, box.top + box.height / 2) });
    };
    const rest = () => sceneRef.current?.lookAt(undefined);
    window.addEventListener("pointermove", look);
    document.documentElement.addEventListener("pointerleave", rest);
    return () => {
      window.removeEventListener("pointermove", look);
      document.documentElement.removeEventListener("pointerleave", rest);
      rest();
    };
  }, [frameRef, isPlayful, hasMotion]);

  // O estado muda no mesmo desenho, para a pose passar de uma à outra.
  useEffect(() => {
    stateRef.current = state;
    sceneRef.current?.setState(state);
    if (!hasMotion) sceneRef.current?.draw(0, Infinity);
  }, [state, hasMotion]);

  return { isUnavailable };
}

function findDirection(pointer: number, center: number): number {
  return Math.max(-1, Math.min(1, (pointer - center) / FULL_TURN_PX));
}
