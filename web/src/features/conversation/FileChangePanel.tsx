import { X } from "lucide-react";
import { countLinesOfKind, getFileName, type DiffLineKind, type FileChange } from "../../domain/fileChange";

const LINE_STYLES: Record<DiffLineKind, { row: string; sign: string; signClass: string; label: string }> = {
  added: { row: "bg-success/12", sign: "+", signClass: "text-success", label: "Adicionada: " },
  removed: { row: "bg-danger/12", sign: "-", signClass: "text-danger", label: "Removida: " },
  unchanged: { row: "text-ink-muted", sign: "", signClass: "", label: "" },
};

interface FileChangePanelProps {
  change: FileChange;
  onClose: () => void;
}

export function FileChangePanel({ change, onClose }: FileChangePanelProps) {
  return (
    <aside aria-label={`Mudança em ${getFileName(change)}`} className="flex min-w-0 flex-1 flex-col rounded-2xl bg-panel max-lg:absolute max-lg:inset-0 max-lg:z-10">
      <div className="flex items-center justify-between p-3">
        <h2 className="rounded-[10px] bg-bubble px-4 py-2 text-[13px] font-medium">{getFileName(change)}</h2>
        <button type="button" onClick={onClose} aria-label="Fechar mudança" className="rounded-lg p-2 text-ink-muted hover:text-ink">
          <X size={18} aria-hidden="true" />
        </button>
      </div>
      <p className="flex gap-4 border-b border-line px-6 pt-1 pb-4 font-mono text-[13px] text-ink-muted">
        <span className="min-w-0 flex-1 truncate">{change.path}</span>
        <span className="text-success">+{countLinesOfKind(change, "added")}</span>
        <span className="text-danger">-{countLinesOfKind(change, "removed")}</span>
      </p>
      <div tabIndex={0} role="region" aria-label="Código" className="min-h-0 flex-1 overflow-auto py-3 font-mono text-[13px]">
        <ol className="w-max min-w-full">
          {change.lines.map((line) => {
            const style = LINE_STYLES[line.kind];
            return (
              <li key={`${line.kind}-${line.lineNumber}`} className={`flex h-7 items-center pr-6 ${style.row}`}>
                <span className="w-11 text-right text-xs text-ink-muted">{line.lineNumber}</span>
                <span aria-hidden="true" className={`w-9 text-center ${style.signClass}`}>
                  {style.sign}
                </span>
                <code className="whitespace-pre">
                  {style.label && <span className="sr-only">{style.label}</span>}
                  {line.text}
                </code>
              </li>
            );
          })}
        </ol>
      </div>
    </aside>
  );
}
