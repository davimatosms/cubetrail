import { isPhone } from "../domain/phone";

const isMac = /Mac|iPhone|iPad/.test(navigator.platform);

export const SHORTCUTS = {
  search: isMac ? "⌘K" : "Ctrl K",
  newThread: isMac ? "⇧⌘O" : "Ctrl Shift O",
  settings: isMac ? "⌘," : "Ctrl ,",
  approve: isMac ? "⌘ ↩" : "Ctrl ↩",
  reject: isMac ? "⌘ ⌫" : "Ctrl ⌫",
};

/** Atalhos ficam parados enquanto uma janela espera resposta. */
export function isShortcut(event: KeyboardEvent): boolean {
  return (isMac ? event.metaKey : event.ctrlKey) && !event.altKey && !document.querySelector("dialog[open]") && !isPhone();
}
