/** "skipped" representa um trecho igual que ficou de fora. */
export type DiffLineKind = "added" | "removed" | "unchanged" | "skipped";

export interface DiffLine {
  kind: DiffLineKind;
  number?: number;
  text: string;
}

export interface FileChange {
  path: string;
  diff: { added: number; removed: number; lines: DiffLine[]; truncated: boolean };
}

export function getFileName(path: string): string {
  return path.split("/").at(-1) || path;
}

export function describeFileChanges(changes: FileChange[]): string {
  const added = changes.reduce((sum, change) => sum + change.diff.added, 0);
  const removed = changes.reduce((sum, change) => sum + change.diff.removed, 0);
  const files = changes.length > 1 ? `${changes.length} arquivos, ` : "";
  return `${files}${added} ${added === 1 ? "linha nova" : "linhas novas"}, ${removed} ${removed === 1 ? "removida" : "removidas"}`;
}

/** Caracteres invisíveis podem fazer um texto parecer outro na hora de aprovar, então aparecem pelo código. */
export function revealHiddenCharacters(text: string): string {
  return text.replace(/[\u200b-\u200f\u202a-\u202e\u2060-\u2069\ufeff]/g, (character) => `\\u${character.charCodeAt(0).toString(16).padStart(4, "0")}`);
}
