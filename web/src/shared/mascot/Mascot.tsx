import { useId } from "react";
import type { Appearance } from "../../domain/agent";
import { findAccessory } from "../../domain/look";
import type { AgentState } from "../../domain/agentState";
import { BEAK_PATH, EYE_PATH, FACE_PATH, HAPPY_EYE_PATH, HOOD_PATH, MASCOT_COLORS, MOUTH_PATH, SAD_BROWS_PATH, SPARKLE_PATH, WING_PATH } from "./mascotArtwork";
import { MascotAccessory } from "./MascotAccessory";
import "./mascot.css";

interface MascotProps {
  agent: Appearance;
  size: number;
  /** Sem estado, o pinguim é um retrato parado. */
  state?: AgentState;
  /** Mostra a pose, mas só pisca. Para listas, onde vários pinguins aparecem juntos. */
  isCalm?: boolean;
}

const EYE_CENTERS = [406, 630];

/** Decorativo: o nome e o estado do agente sempre aparecem em texto ao lado. */
export function Mascot({ agent, size, state, isCalm }: MascotProps) {
  const gradientId = useId();
  const colors = MASCOT_COLORS[agent.color];
  const hasOpenBeak = state === "waiting" || state === "done";

  return (
    <svg width={size} height={size} viewBox="0 0 1024 1024" aria-hidden="true" data-state={state} className={`mascot shrink-0 ${isCalm ? "is-calm" : ""}`}>
      <defs>
        <linearGradient id={gradientId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor={colors.light} />
          <stop offset="1" stopColor={colors.dark} />
        </linearGradient>
      </defs>
      <rect width="1024" height="1024" rx="320" fill={`url(#${gradientId})`} />
      <rect x="26" y="26" width="972" height="972" rx="296" fill="none" stroke="#fff" strokeOpacity="0.55" strokeWidth="44" />
      <g className="mascot-head">
        <g className="mascot-pose">
          <path d={HOOD_PATH} fill={colors.hood} />
          <path d={FACE_PATH} transform="translate(133 42) scale(0.74)" fill="#fff" />
          {state === "done" ? <HappyEyes /> : <Eyes />}
          {state === "error" && <path d={SAD_BROWS_PATH} fill="none" stroke="#17171B" strokeWidth="26" strokeLinecap="round" />}
          {hasOpenBeak && <path d={MOUTH_PATH} transform="translate(518 650)" fill="#C4482B" />}
          <path d={BEAK_PATH} transform="translate(518 650)" fill="#FF9A4A" />
          <MascotAccessory accessory={findAccessory(agent)} />
        </g>
      </g>
      {state === "waiting" && <path className="mascot-wing" d={WING_PATH} fill={colors.hood} />}
      {state === "thinking" && (
        <g className="mascot-thought" fill="#fff">
          <circle cx="812" cy="262" r="26" />
          <circle cx="874" cy="188" r="42" />
        </g>
      )}
      {state === "done" && (
        <g fill="#fff">
          <g transform="translate(168 236) scale(0.84)">
            <path className="mascot-sparkle" d={SPARKLE_PATH} />
          </g>
          <g transform="translate(858 300) scale(1.04)">
            <path className="mascot-sparkle" d={SPARKLE_PATH} />
          </g>
        </g>
      )}
    </svg>
  );
}

function Eyes() {
  return (
    <g className="mascot-gaze">
      <g className="mascot-eyes">
        {EYE_CENTERS.map((x) => (
          <g key={x} className="mascot-eye" style={{ transformOrigin: `${x}px 500px` }}>
            <path d={EYE_PATH} transform={`translate(${x} 500)`} fill="#17171B" />
          </g>
        ))}
      </g>
    </g>
  );
}

function HappyEyes() {
  return (
    <>
      <ellipse cx="318" cy="608" rx="46" ry="28" fill="#FF9CC2" />
      <ellipse cx="712" cy="608" rx="46" ry="28" fill="#FF9CC2" />
      {EYE_CENTERS.map((x) => (
        <path key={x} d={HAPPY_EYE_PATH} transform={`translate(${x} 500)`} fill="none" stroke="#17171B" strokeWidth="36" strokeLinecap="round" />
      ))}
    </>
  );
}
