type KeyPress = Pick<KeyboardEvent, "code" | "ctrlKey" | "altKey" | "shiftKey" | "metaKey">;

const SYMBOLS: Record<string, string> = { Control: "⌃", Alt: "⌥", Shift: "⇧", Meta: "⌘" };
const NAMES: Record<string, string> = { Alt: "Option", Meta: "Command" };

/** As teclas apertadas, ou nulo se o servidor não as aceitaria (`shortcutPattern`). */
export function buildShortcut({ code, ctrlKey, altKey, shiftKey, metaKey }: KeyPress): string | null {
  const modifiers = [ctrlKey && "Control", altKey && "Alt", shiftKey && "Shift", metaKey && "Meta"].filter((name) => name !== false);
  if (modifiers.length < 2 || !/^(Space|Key[A-Z]|Digit\d)$/.test(code)) return null;
  return [...modifiers, code].join("+");
}

/** Cada tecla, como aparece no teclado do Mac e como se lê em voz alta. */
export function describeShortcut(shortcut: string): { symbol: string; name: string }[] {
  return shortcut.split("+").map((key) => {
    const label = key.replace(/^(Key|Digit)/, "");
    return { symbol: SYMBOLS[key] ?? label, name: NAMES[key] ?? label };
  });
}
