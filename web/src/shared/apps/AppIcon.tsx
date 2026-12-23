import { Puzzle } from "lucide-react";
import { APP_ARTWORK } from "./appArtwork";

/** Decorativo: o nome do app sempre aparece em texto ao lado. */
export function AppIcon({ name, size = 44 }: { name: string; size?: number }) {
  const artwork = APP_ARTWORK[name];
  return (
    <span className={`grid shrink-0 place-items-center rounded-[27%] ${artwork ? "bg-white" : "bg-control"}`} style={{ width: size, height: size }}>
      {artwork ? (
        <svg viewBox="0 0 24 24" width={size * 0.55} height={size * 0.55} fill={artwork.color} aria-hidden="true">
          <path d={artwork.path} />
        </svg>
      ) : (
        <Puzzle size={size * 0.5} aria-hidden="true" />
      )}
    </span>
  );
}
