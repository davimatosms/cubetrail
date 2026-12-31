import { useUndoAnswer, useUndoPreview } from "../../api/fileChanges";
import { countFiles, describeEffect, staysAsItIs } from "../../domain/fileUndo";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";

interface UndoDialogProps {
  threadId: string;
  messageId: string;
  onClose: () => void;
  onDone: () => void;
}

export function UndoDialog({ threadId, messageId, onClose, onDone }: UndoDialogProps) {
  const preview = useUndoPreview(threadId, messageId);
  const undo = useUndoAnswer(threadId, messageId);
  const count = preview.data?.filter(({ effect }) => !staysAsItIs(effect)).length ?? 0;

  return (
    <ConfirmDialog
      title="Undo the changes of this answer?"
      confirmLabel={preview.data ? (count > 0 ? `Undo ${countFiles(count)}` : "Nothing to undo") : "Undo"}
      isDanger={false}
      isWorking={count === 0 || undo.isPending}
      error={undo.error ?? preview.error}
      onConfirm={() => undo.mutate(undefined, { onSuccess: onDone })}
      onClose={onClose}
    >
      <p>The files go back to how they were before it.</p>
      <ul aria-label="Files" className="mt-4 max-h-[40vh] divide-y divide-line overflow-y-auto border-y border-line">
        {preview.data?.map(({ path, effect }) => (
          <li key={path} className="py-3">
            <span className="block font-medium wrap-anywhere text-ink">{path}</span>
            <span className={`text-detail ${staysAsItIs(effect) ? "text-attention" : ""}`}>{describeEffect(effect)}</span>
          </li>
        ))}
      </ul>
      <p className="mt-3 text-detail">What commands changed does not go back.</p>
    </ConfirmDialog>
  );
}
