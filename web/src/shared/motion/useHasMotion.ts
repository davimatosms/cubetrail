import { useSyncExternalStore } from "react";
import { useSettings } from "../../api/settings";

const reducedMotion = () => window.matchMedia("(prefers-reduced-motion: reduce)");

function subscribe(onChange: () => void): () => void {
  const query = reducedMotion();
  query.addEventListener("change", onChange);
  return () => query.removeEventListener("change", onChange);
}

/** Para movimento feito em JavaScript. O feito em CSS já é desligado em `styles.css`. */
export function useHasMotion(): boolean {
  const isReduced = useSyncExternalStore(subscribe, () => reducedMotion().matches);
  const { data: settings } = useSettings();
  return !isReduced && (settings?.animations ?? true);
}
