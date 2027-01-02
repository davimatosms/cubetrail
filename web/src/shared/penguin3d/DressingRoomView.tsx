import { ChevronLeft, ChevronRight } from "lucide-react";
import { useCallback, useEffect, useRef, type PointerEvent, type ReactNode } from "react";
import type { Appearance } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../mascot/Mascot";
import { MASCOT_COLORS } from "../mascot/mascotArtwork";
import { useHasMotion } from "../motion/useHasMotion";
import type { DressingRoom } from "./dressingRoom";
import { usePenguinScene } from "./usePenguinScene";

const TURN_PER_PX = 0.011;
const TURN_BUTTON = "absolute top-1/2 flex size-10 -translate-y-1/2 items-center justify-center rounded-full bg-panel text-ink hover:bg-control";

interface DressingRoomViewProps {
  agent: Appearance;
  state: AgentState;
  /** O que fica por cima da cena. */
  children: ReactNode;
}

/** O pinguim grande, que gira ao arrastar. Ocupa todo o espaço do elemento de fora. */
export function DressingRoomView({ agent, state, children }: DressingRoomViewProps) {
  const frameRef = useRef<HTMLDivElement>(null);
  const roomRef = useRef<DressingRoom>(undefined);
  const heldAtRef = useRef<number>(undefined);
  const hasMotion = useHasMotion();
  const load = useCallback(async (look: Appearance, first: AgentState) => {
    const { createDressingRoom } = await import("./dressingRoom");
    const { clientWidth, clientHeight } = frameRef.current ?? { clientWidth: 1, clientHeight: 1 };
    const room = createDressingRoom(look, first, Math.max(1, clientWidth), Math.max(1, clientHeight));
    room.canvas.style.cssText = "display:block;width:100%;height:100%";
    return (roomRef.current = room);
  }, []);
  const { isUnavailable } = usePenguinScene(frameRef, { agent, state, hasMotion, isPlayful: false, load });

  useEffect(() => {
    const frame = frameRef.current;
    if (!frame) return;
    const observer = new ResizeObserver(() => {
      if (frame.clientWidth === 0 || frame.clientHeight === 0) return;
      roomRef.current?.resize(frame.clientWidth, frame.clientHeight);
      roomRef.current?.draw(0, hasMotion ? 0 : Infinity);
    });
    observer.observe(frame);
    return () => observer.disconnect();
  }, [hasMotion]);

  const turnBy = (angle: number) => {
    roomRef.current?.turnBy(angle);
    if (!hasMotion) roomRef.current?.draw(0, Infinity);
  };
  const move = ({ clientX, clientY, currentTarget }: PointerEvent) => {
    if (heldAtRef.current !== undefined) {
      turnBy((clientX - heldAtRef.current) * TURN_PER_PX);
      heldAtRef.current = clientX;
      return;
    }
    if (!hasMotion) return;
    const { left, top, width, height } = currentTarget.getBoundingClientRect();
    roomRef.current?.lookAt({ x: ((clientX - left) / width) * 2 - 1, y: 0.6 - ((clientY - top) / height) * 1.6 });
  };
  const release = () => (heldAtRef.current = undefined);

  return (
    <>
      <div
        ref={frameRef}
        aria-hidden="true"
        className="absolute inset-0 flex cursor-grab touch-none items-center justify-center active:cursor-grabbing"
        style={{ background: MASCOT_COLORS[agent.color].light }}
        onPointerDown={(event) => {
          heldAtRef.current = event.clientX;
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={move}
        onPointerUp={release}
        onPointerCancel={release}
        onPointerLeave={() => roomRef.current?.lookAt(undefined)}
      >
        {isUnavailable && <Mascot agent={agent} size={320} state={state} />}
      </div>
      <button type="button" aria-label="Turn left" onClick={() => turnBy(-0.8)} className={`left-6 ${TURN_BUTTON}`}>
        <ChevronLeft size={20} aria-hidden="true" />
      </button>
      <button type="button" aria-label="Turn right" onClick={() => turnBy(0.8)} className={`right-6 ${TURN_BUTTON}`}>
        <ChevronRight size={20} aria-hidden="true" />
      </button>
      {children}
    </>
  );
}
