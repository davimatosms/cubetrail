import type { WorkKind } from "../../domain/toolActivity";

/** Origem: design/telas/v3/pinguim.js. */
const DRAWINGS: Record<WorkKind, string> = {
  read: "M18 14H38L48 24V50H18ZM38 14V24H48M25 33H41M25 41H37",
  write: "M17 47L20 36L41 15L49 23L28 44ZM36 20L44 28",
  run: "M17 22L28 32L17 42M33 44H48",
  web: "M49 32A17 17 0 1 1 15 32A17 17 0 1 1 49 32M15 32H49M32 15C22 25 22 39 32 49C42 39 42 25 32 15",
};

/** O objeto do trabalho atual. Decorativo: o texto do estado diz a mesma coisa. */
export function WorkBadge({ kind, size }: { kind: WorkKind; size: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true" data-work={kind} className="work-badge">
      <circle cx="32" cy="32" r="30" fill="#F2F2F2" stroke="#0E0E0E" strokeWidth="4" />
      <path d={DRAWINGS[kind]} fill="none" stroke="#17171B" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}
