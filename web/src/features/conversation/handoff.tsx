import type { ReactNode } from "react";

/** O que as janelas de exportar e de receber contexto têm em comum. */
export const FILE_NAME = "HANDOFF.md";

export interface Handoff {
  content: string;
  hidden_keys: number;
}

export function Actions({ children }: { children: ReactNode }) {
  return <div className="flex flex-wrap justify-end gap-2">{children}</div>;
}

export function describeHiddenKeys(count: number): string {
  return count === 1 ? "1 possible key was hidden." : `${count} possible keys were hidden.`;
}
