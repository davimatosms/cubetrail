import { useId } from "react";
import type { Agent } from "../../domain/agent";
import { BEAK_PATH, EYE_PATH, FACE_PATH, HOOD_PATH, MASCOT_COLORS } from "./mascotArtwork";
import { MascotAccessory } from "./MascotAccessory";

interface MascotProps {
  agent: Pick<Agent, "color" | "accessory">;
  size: number;
}

/** Decorativo: o nome do agente sempre aparece em texto ao lado. */
export function Mascot({ agent, size }: MascotProps) {
  const gradientId = useId();
  const colors = MASCOT_COLORS[agent.color];

  return (
    <svg width={size} height={size} viewBox="0 0 1024 1024" aria-hidden="true" className="shrink-0">
      <defs>
        <linearGradient id={gradientId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stopColor={colors.light} />
          <stop offset="1" stopColor={colors.dark} />
        </linearGradient>
      </defs>
      <rect width="1024" height="1024" rx="320" fill={`url(#${gradientId})`} />
      <rect x="26" y="26" width="972" height="972" rx="296" fill="none" stroke="#fff" strokeOpacity="0.55" strokeWidth="44" />
      <path d={HOOD_PATH} fill={colors.hood} />
      <path d={FACE_PATH} transform="translate(133 42) scale(0.74)" fill="#fff" />
      <path d={EYE_PATH} transform="translate(406 500)" fill="#17171B" />
      <path d={EYE_PATH} transform="translate(630 500)" fill="#17171B" />
      <path d={BEAK_PATH} transform="translate(518 650)" fill="#FF9A4A" />
      <MascotAccessory accessory={agent.accessory} />
    </svg>
  );
}
