import { useEffect, useEffectEvent } from "react";
import type { ApprovalDecision } from "../../domain/approval";
import { isShortcut } from "../../shared/shortcuts";

/** Tempo para a pessoa ver o pedido. Quem repete o atalho não responde sem querer ao próximo. */
export const MIN_READING_MS = 500;

export function useDecisionShortcuts(isOn: boolean, onDecide: (decision: ApprovalDecision) => void) {
  const handleKeyDown = useEffectEvent((event: KeyboardEvent, shownAt: number) => {
    const decision = ({ Enter: "approved", Backspace: "rejected" } as const)[event.key];
    if (!decision || !isShortcut(event) || event.shiftKey || event.repeat || event.isComposing) return;
    // Com texto no campo, as mesmas teclas enviam a mensagem ou apagam a linha.
    if ((event.target instanceof HTMLTextAreaElement || event.target instanceof HTMLInputElement) && event.target.value) return;
    if (performance.now() - shownAt < MIN_READING_MS) return;
    event.preventDefault();
    onDecide(decision);
  });

  useEffect(() => {
    if (!isOn) return;
    const shownAt = performance.now();
    const listener = (event: KeyboardEvent) => handleKeyDown(event, shownAt);
    // Antes do campo de mensagem, que apaga o texto ao enviar.
    window.addEventListener("keydown", listener, { capture: true });
    return () => window.removeEventListener("keydown", listener, { capture: true });
  }, [isOn]);
}
