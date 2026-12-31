import { useEffect, useState } from "react";
import type { AskMessage } from "../ask/useAskWindow";
import type { DictationMessage } from "../conversation/useDictation";

/** O que só o app do Mac sabe. Chega de `desktop/macos/island.swift`. */
export interface MacState {
  /** Largura do recorte da câmera, em pontos. */
  notch: number;
  /** Altura da faixa fechada. */
  height: number;
  /** A janela do CubeTrail está à frente das outras. */
  isAppActive: boolean;
  isHovering: boolean;
}

/** `left` é a distância da borda esquerda até o centro da câmera. Tudo zero esconde a ilha. */
export type MacMessage = { ready: true } | { open: string } | { left: number; width: number; height: number };

declare global {
  interface Window {
    webkit?: {
      messageHandlers?: {
        island?: { postMessage: (message: MacMessage) => void };
        ask?: { postMessage: (message: AskMessage) => void };
        dictation?: { postMessage: (message: DictationMessage) => void };
      };
    };
  }
}

export function tellMac(message: MacMessage) {
  window.webkit?.messageHandlers?.island?.postMessage(message);
}

/** Vazio até o app do Mac responder, e sempre vazio num navegador comum. */
export function useMac(): MacState | undefined {
  const [state, setState] = useState<MacState>();
  useEffect(() => {
    const update = (event: Event) => setState((event as CustomEvent<MacState>).detail);
    window.addEventListener("cubetrail:island", update);
    tellMac({ ready: true });
    return () => window.removeEventListener("cubetrail:island", update);
  }, []);
  return state;
}
