export type DiffLineKind = "added" | "removed" | "unchanged";

export interface DiffLine {
  kind: DiffLineKind;
  lineNumber: number;
  text: string;
}

export interface FileChange {
  path: string;
  lines: DiffLine[];
}

export function countLinesOfKind(change: FileChange, kind: DiffLineKind): number {
  return change.lines.filter((line) => line.kind === kind).length;
}

export function getFileName(change: FileChange): string {
  return change.path.split("/").at(-1) ?? change.path;
}

export function describeFileChange(change: FileChange): string {
  const added = countLinesOfKind(change, "added");
  const removed = countLinesOfKind(change, "removed");
  return `${added} ${added === 1 ? "linha nova" : "linhas novas"}, ${removed} ${removed === 1 ? "removida" : "removidas"}`;
}
