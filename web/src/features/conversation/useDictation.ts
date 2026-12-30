import { useCallback, useEffect, useRef, useState } from "react";

export const DICTATION_LANGUAGES = { "en-US": "English", "pt-BR": "Portuguese" };
export type DictationLanguage = keyof typeof DICTATION_LANGUAGES;
export type DictationProblem = "denied" | "no-microphone" | "unsupported" | "failed";
type DictationState = "idle" | "starting" | "preparing" | "listening";

/** Para `desktop/macos/dictation.swift`, que abre o microfone. Sem idioma, vale o último usado. */
export type DictationMessage = { start: number; language?: DictationLanguage } | { finish: true } | { cancel: true } | { settings: true };

interface DictationEvent {
  id: number;
  state?: DictationState;
  language?: DictationLanguage;
  /** Tudo o que foi dito até agora, e não só a novidade. */
  text?: string;
  problem?: DictationProblem;
}

let lastId = 0;

function tellMac(message: DictationMessage) {
  window.webkit?.messageHandlers?.dictation?.postMessage(message);
}

/** Ditado do app do Mac. Num navegador comum, ou em um macOS sem o reconhecimento novo, não está disponível. */
export function useDictation(onText: (text: string) => void) {
  const [state, setState] = useState<DictationState>("idle");
  const [language, setLanguage] = useState<DictationLanguage>("en-US");
  const [problem, setProblem] = useState<DictationProblem | null>(null);
  /** O ditado que ainda pode escrever. Zero quando nenhum pode. */
  const currentId = useRef(0);
  const write = useRef(onText);
  useEffect(() => {
    write.current = onText;
  });

  useEffect(() => {
    function receive(event: Event) {
      const news = (event as CustomEvent<DictationEvent>).detail;
      if (news.id !== currentId.current) return;
      if (news.language) setLanguage(news.language);
      if (news.text !== undefined) write.current(news.text);
      if (news.problem) setProblem(news.problem);
      if (news.state) setState(news.state);
      if (news.state === "idle") currentId.current = 0;
    }
    window.addEventListener("cubetrail:dictation", receive);
    return () => window.removeEventListener("cubetrail:dictation", receive);
  }, []);

  const cancel = useCallback(() => {
    if (currentId.current === 0) return;
    currentId.current = 0;
    setState("idle");
    tellMac({ cancel: true });
  }, []);
  useEffect(() => cancel, [cancel]); // Ao sair da conversa.

  return {
    isAvailable: window.webkit?.messageHandlers?.dictation !== undefined,
    isOn: state !== "idle",
    state,
    language,
    problem,
    start(chosen?: DictationLanguage) {
      currentId.current = ++lastId;
      setProblem(null);
      setState("starting");
      tellMac({ start: lastId, language: chosen });
    },
    /** Para de ouvir. As últimas palavras ainda chegam. */
    finish() {
      setState("idle");
      tellMac({ finish: true });
    },
    cancel,
    openSettings: () => tellMac({ settings: true }),
  };
}

export type Dictation = ReturnType<typeof useDictation>;
