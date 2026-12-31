import { useEffect, useRef, useState, type RefObject } from "react";
import type { Agent } from "../../domain/agent";
import { useHasMotion } from "../motion/useHasMotion";
import { playScene } from "./playScene";
import type { WelcomeScene, WelcomeView } from "./welcomeScene";

type Look = Pick<Agent, "color" | "accessory">;

/** Em uma janela baixa, a cena ainda fica com uma parte do alto. */
const MAX_COVERED = 0.75;
const GUIDE: Look = { color: "blue", accessory: "none" };

interface WelcomeCampProps {
  view: WelcomeView;
  /** Quem chega andando. Sem ninguém, quem recebe é o pinguim da marca. */
  team?: Look[];
  /** O texto embaixo da cena. A equipe fica logo acima dele. */
  textRef?: RefObject<HTMLElement | null>;
}

/** O acampamento atrás do primeiro uso. Decorativo: sem 3D, o fundo fica escuro e nada se perde. */
export function WelcomeCamp({ view, team = [], textRef }: WelcomeCampProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const sceneRef = useRef<WelcomeScene>(undefined);
  const viewRef = useRef(view);
  const [isReady, setIsReady] = useState(false);
  const hasMotion = useHasMotion();
  const looks = JSON.stringify(team.map(({ color, accessory }): Look => ({ color, accessory })));

  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) return;
    let isGone = false;
    let stop = () => {};
    // Baixa o 3D só aqui, para o texto aparecer antes.
    import("./welcomeScene")
      .then(({ createWelcomeScene }) => {
        if (isGone) return;
        const scene = createWelcomeScene(GUIDE, JSON.parse(looks) as Look[], viewRef.current, frame.clientWidth, frame.clientHeight);
        sceneRef.current = scene;
        frame.prepend(scene.canvas);
        const fit = () => {
          if (frame.clientWidth === 0) return;
          const text = textRef?.current;
          const covered = text ? Math.min(frame.clientHeight * MAX_COVERED, frame.getBoundingClientRect().bottom - text.getBoundingClientRect().top) : 0;
          frame.style.setProperty("--covered", `${covered}px`);
          scene.resize(frame.clientWidth, frame.clientHeight, covered);
          if (!hasMotion) scene.draw(0, Infinity);
        };
        const observer = new ResizeObserver(fit);
        observer.observe(frame);
        if (textRef?.current) observer.observe(textRef.current);
        const pause = hasMotion ? playScene(scene) : () => {};
        stop = () => {
          observer.disconnect();
          pause();
          scene.canvas.remove();
          sceneRef.current = undefined;
          scene.dispose();
        };
        setIsReady(true);
      })
      .catch((error: unknown) => console.warn("3D is not available", error));
    return () => {
      isGone = true;
      stop();
    };
  }, [looks, hasMotion, textRef]);

  useEffect(() => {
    viewRef.current = view;
    sceneRef.current?.show(view);
    if (!hasMotion) sceneRef.current?.draw(0, Infinity);
  }, [view, hasMotion]);

  return (
    <div ref={frameRef} aria-hidden="true" className={`absolute inset-0 overflow-hidden transition-opacity duration-700 ${isReady ? "" : "opacity-0"}`}>
      {/* A neve escurece até a cor do painel, onde o texto começa. */}
      {textRef && <div className="absolute inset-x-0 bottom-0 h-[calc(var(--covered)+80px)] bg-[linear-gradient(to_top,var(--color-panel)_calc(100%-90px),transparent)]" />}
    </div>
  );
}
