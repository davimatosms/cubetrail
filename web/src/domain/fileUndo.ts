/** Os arquivos que uma resposta mudou. */
export interface AnswerChanges {
  /** A mensagem que a resposta atende. */
  message_id: string;
  files: number;
  /** Maiores que zero depois de desfazer. */
  restored: number;
  kept: number;
}

export type UndoEffect = "restore" | "delete" | "recreate" | "changed" | "no_copy";

export interface UndoFile {
  path: string;
  effect: UndoEffect;
}

const EFFECTS: Record<UndoEffect, string> = {
  restore: "Goes back to the previous text",
  delete: "New file, will be deleted",
  recreate: "Deleted file, comes back",
  changed: "Changed again after this answer. It stays as it is",
  no_copy: "CubeTrail did not keep a copy of it. It stays as it is",
};

export const describeEffect = (effect: UndoEffect) => EFFECTS[effect];
export const staysAsItIs = (effect: UndoEffect) => effect === "changed" || effect === "no_copy";
export const countFiles = (count: number) => `${count} file${count === 1 ? "" : "s"}`;

export function describeUndone({ restored, kept }: AnswerChanges): string {
  return `${countFiles(restored)} ${restored === 1 ? "is back to how it was" : "are back to how they were"}${kept > 0 ? ` · ${kept} kept` : ""}`;
}
