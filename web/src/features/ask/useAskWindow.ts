import { useEffect, useRef } from "react";

/** Para `desktop/macos/ask.swift`. Sem combinação, o atalho fica desligado. */
export type AskMessage = { shortcut: string } | { open: string } | { close: true };

export function tellAskWindow(message: AskMessage) {
  window.webkit?.messageHandlers?.ask?.postMessage(message);
}

/** Chama `onShow` cada vez que o atalho mostra a janela. */
export function useAskWindow(onShow: () => void) {
  const show = useRef(onShow);
  useEffect(() => {
    show.current = onShow;
  });
  useEffect(() => {
    const receive = () => show.current();
    window.addEventListener("cubetrail:ask", receive);
    return () => window.removeEventListener("cubetrail:ask", receive);
  }, []);
}
