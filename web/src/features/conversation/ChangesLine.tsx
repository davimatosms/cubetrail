import { Check, Undo2 } from "lucide-react";
import { countFiles, describeUndone, type AnswerChanges } from "../../domain/fileUndo";

interface ChangesLineProps {
  changes: AnswerChanges;
  onUndo?: (messageId: string) => void;
}

/** No fim da resposta: quantos arquivos ela mudou, e o botão que os devolve. */
export function ChangesLine({ changes, onUndo }: ChangesLineProps) {
  if (changes.restored > 0) {
    return (
      <p className="ml-4 flex items-center gap-1.5 text-detail text-ink-muted">
        <Check size={15} aria-hidden="true" className="shrink-0" />
        {describeUndone(changes)}
      </p>
    );
  }
  return (
    <div className="ml-4 flex min-h-7 items-center gap-3 text-detail text-ink-muted">
      <span>{countFiles(changes.files)} changed</span>
      {onUndo && (
        <button type="button" aria-label={`Undo ${countFiles(changes.files)} changed`} onClick={() => onUndo(changes.message_id)} className="flex h-7 items-center gap-1.5 rounded-full bg-control px-3 font-medium text-ink hover:bg-selected">
          <Undo2 size={14} aria-hidden="true" />
          Undo
        </button>
      )}
    </div>
  );
}
