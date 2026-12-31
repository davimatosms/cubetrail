import { useLayoutEffect, useRef, type RefObject } from "react";
import { useDictation, type DictationLanguage } from "./useDictation";

/** Escreve a fala no rascunho, onde está o cursor. */
export function useDictatedDraft(draft: string, setDraft: (text: string) => void, inputRef?: RefObject<HTMLTextAreaElement | null>) {
  /** O rascunho em volta da fala, e onde ela termina. */
  const spoken = useRef({ before: "", after: "", end: 0 });
  const dictation = useDictation((text) => {
    const { before, after } = spoken.current;
    const spaced = text && `${/\S$/.test(before) ? " " : ""}${text}${/^\S/.test(after) ? " " : ""}`;
    spoken.current.end = before.length + spaced.length;
    setDraft(before + spaced + after);
  });

  // O React leva o cursor para o fim. A pessoa pode estar ditando no meio do texto.
  useLayoutEffect(() => {
    if (dictation.isOn) inputRef?.current?.setSelectionRange(spoken.current.end, spoken.current.end);
  }, [draft, dictation.isOn, inputRef]);

  /** Também para trocar de idioma no meio: o que já foi dito fica. */
  function startDictation(language?: DictationLanguage) {
    const input = inputRef?.current;
    const start = input?.selectionStart ?? draft.length, end = input?.selectionEnd ?? draft.length;
    spoken.current = { before: draft.slice(0, start), after: draft.slice(end), end };
    input?.focus();
    dictation.start(language);
  }

  return { dictation, startDictation };
}
