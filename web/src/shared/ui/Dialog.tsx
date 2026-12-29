import { X } from "lucide-react";
import { useId, useLayoutEffect, useRef, type ComponentProps, type ReactNode } from "react";
import { enterDialog, leaveDialog } from "../motion/enterAndLeave";

interface DialogProps {
  title: string;
  onClose: () => void;
  children: ReactNode;
}

/** Janela sobre a tela. Quem a usa decide quando ela existe. */
export function Dialog({ title, onClose, children }: DialogProps) {
  const titleId = useId();
  return (
    <DialogFrame aria-labelledby={titleId} onClose={onClose} className="m-auto w-[min(32rem,calc(100vw-2rem))] overflow-y-auto rounded-large p-6">
      <div className="flex items-start justify-between gap-4">
        <h2 id={titleId} className="text-section font-semibold wrap-anywhere">
          {title}
        </h2>
        <button type="button" onClick={onClose} aria-label="Close" className="-mt-1 -mr-2 rounded-small p-2 text-ink-muted hover:text-ink">
          <X size={18} aria-hidden="true" />
        </button>
      </div>
      <div className="mt-4 flex flex-col gap-4">{children}</div>
    </DialogFrame>
  );
}

/** A janela sem conteúdo. Precisa de um nome acessível. */
export function DialogFrame({ onClose, onKeyDown, className, ...props }: Omit<ComponentProps<"dialog">, "onClose"> & { onClose: () => void }) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  // Antes de pintar a tela, para o diálogo não piscar, e antes de sair da página, para copiá-lo.
  useLayoutEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) return;
    dialog.showModal();
    // Ao abrir, o navegador foca o botão de fechar. Quem abriu uma janela com campo quer escrever.
    dialog.querySelector<HTMLElement>("input, textarea")?.focus();
    enterDialog(dialog);
    return () => {
      leaveDialog(dialog);
      dialog.close();
    };
  }, []);

  return (
    <dialog
      {...props}
      ref={dialogRef}
      // O navegador só deixa impedir o primeiro Esc. Tratar a tecla evita que ele feche sozinho.
      onKeyDown={(event) => {
        onKeyDown?.(event);
        if (event.key !== "Escape" || event.defaultPrevented || event.nativeEvent.isComposing) return;
        event.preventDefault();
        if (!event.repeat) onClose();
      }}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
      // Com o foco fora da janela, a tecla não passa por ela. Se ainda existe, volta a abrir.
      onClose={(event) => {
        const dialog = event.currentTarget;
        if (event.target === dialog && dialog.isConnected && !dialog.open) dialog.showModal();
      }}
      className={`max-h-[calc(100dvh-2rem)] border border-line bg-panel text-ink backdrop:bg-black/70 ${className}`}
    />
  );
}
