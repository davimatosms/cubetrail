import { useCallback, useEffect, useRef, useState } from "react";
import type { AgentState } from "../../domain/agentState";
import { useHasMotion } from "../motion/useHasMotion";
import type { CampMember, CampScene, CampSpot } from "./camp";
import { playScene } from "./playScene";

/** Monta a cena do acampamento em `frameRef` e diz onde cada pinguim ficou. */
export function useCampScene(team: CampMember[]) {
  const frameRef = useRef<HTMLDivElement>(null);
  const sceneRef = useRef<CampScene>(undefined);
  const statesRef = useRef(new Map<string, AgentState>());
  const [spots, setSpots] = useState<CampSpot[]>([]);
  const [isUnavailable, setIsUnavailable] = useState(false);
  const hasMotion = useHasMotion();
  // Só refaz a cena quando muda quem está nela, não a cada mensagem que chega.
  const members = JSON.stringify(team.map(({ id, color, accessory, look }): CampMember => ({ id, color, accessory, look })));

  useEffect(() => {
    const frame = frameRef.current;
    const present = JSON.parse(members) as CampMember[];
    if (!frame || present.length === 0) return;
    let isGone = false;
    let stop = () => {};
    // Baixa o 3D só aqui, para o resto do app abrir leve.
    import("./camp")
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
