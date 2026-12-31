import { useReturnToMessage, type ReturnMode } from "../../api/returnToMessage";
import type { Thread } from "../../domain/conversation";
import type { TimelineItem } from "../../domain/timeline";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";

export interface ReturnRequest {
  mode: ReturnMode;
  message: Extract<TimelineItem, { type: "message" }>;
}

interface ReturnDialogProps extends ReturnRequest {
  thread: Thread;
  /** Recebe a conversa onde a pessoa continua. */
  onDone: (thread: Thread) => void;
  onClose: () => void;
}

export function ReturnDialog({ mode, message, thread, onDone, onClose }: ReturnDialogProps) {
  const { mutate, isPending, error } = useReturnToMessage(thread.id);
  const isRewind = mode === "rewind";

  return (
    <ConfirmDialog
      title={isRewind ? "Go back to this message?" : "Branch from this message?"}
      confirmLabel={isRewind ? "Go back" : "Create conversation"}
      isDanger={isRewind}
      isWorking={isPending}
      error={error}
      onConfirm={() => mutate({ mode, messageId: message.id }, { onSuccess: onDone })}
      onClose={onClose}
    >
      <p>
        {isRewind
          ? "This message and everything after it will be deleted forever. Its text goes back to the message box."
          : "A new conversation starts with everything before this message. This one stays as it is."}
      </p>
      <p className="mt-2">Files don’t go back: what the agents changed in the project stays changed.{isRewind && " To undo the changes of an answer, use its Undo button first."}</p>
      {message.attachments?.length ? <p className="mt-2">Attach the files of this message again if you still need them.</p> : null}
    </ConfirmDialog>
  );
}
