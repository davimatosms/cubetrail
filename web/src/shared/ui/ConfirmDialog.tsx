import type { ReactNode } from "react";
import { ErrorNotice } from "../feedback/Notice";
import { Button } from "./Button";
import { Dialog } from "./Dialog";

interface ConfirmDialogProps {
  title: string;
  confirmLabel: string;
  /** Vermelho quando a ação perde alguma coisa. */
  isDanger?: boolean;
  /** O botão espera, enquanto a ação roda ou não é possível. */
  isWorking: boolean;
  error?: unknown;
  onConfirm: () => void;
  onClose: () => void;
  children: ReactNode;
}

export function ConfirmDialog({ title, confirmLabel, isDanger = true, isWorking, error, onConfirm, onClose, children }: ConfirmDialogProps) {
  return (
    <Dialog title={title} onClose={onClose}>
      <div className="text-ink-muted">{children}</div>
      {error ? <ErrorNotice error={error} /> : null}
      <div className="flex justify-end gap-3">
        <Button variant="secondary" onClick={onClose}>
          Cancel
        </Button>
        <Button variant={isDanger ? "danger" : "primary"} disabled={isWorking} onClick={onConfirm}>
          {confirmLabel}
        </Button>
      </div>
    </Dialog>
  );
}
