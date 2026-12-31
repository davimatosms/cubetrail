import { AudioLines, Mic } from "lucide-react";
import type { Dictation } from "./useDictation";

/** Nada aparece onde não há ditado. */
export function DictationButton({ dictation, onStart }: { dictation: Dictation; onStart: () => void }) {
  if (!dictation.isAvailable) return null;
  const label = dictation.isOn ? "Stop dictation" : "Dictate";
  return (
    <button
      type="button"
      onClick={() => (dictation.isOn ? dictation.finish() : onStart())}
      aria-label={label}
      title={label}
      className={`grid size-9 shrink-0 place-items-center rounded-full ${dictation.isOn ? "bg-control text-ink ring-2 ring-ink ring-inset" : "text-ink-muted hover:text-ink"}`}
    >
      {dictation.isOn ? <AudioLines size={18} aria-hidden="true" /> : <Mic size={18} aria-hidden="true" />}
    </button>
  );
}
