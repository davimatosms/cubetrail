import { X } from "lucide-react";
import { useState } from "react";
import { getFileName, revealHiddenCharacters, type DiffLineKind, type FileChange } from "../../domain/fileChange";
import { animatePanel } from "../../shared/motion/enterAndLeave";

const LINE_STYLES: Record<DiffLineKind, { row: string; sign: string; signClass: string; label: string }> = {
  added: { row: "bg-success/12", sign: "+", signClass: "text-success", label: "Added: " },
  removed: { row: "bg-danger/12", sign: "-", signClass: "text-danger", label: "Removed: " },
  unchanged: { row: "text-ink-muted", sign: "", signClass: "", label: "" },
  skipped: { row: "text-ink-muted", sign: "", signClass: "", label: "" },
};

interface FileChangePanelProps {
  files: FileChange[];
  onClose: () => void;
}

export function FileChangePanel({ files, onClose }: FileChangePanelProps) {
  const [selectedPath, setSelectedPath] = useState(files[0]?.path);
  const change = files.find(({ path }) => path === selectedPath) ?? files[0];
  if (!change) return null;

  return (
    <aside ref={animatePanel} aria-label={`Change to ${getFileName(change.path)}`} className="flex min-w-0 flex-1 flex-col rounded-panel bg-panel max-lg:fixed max-lg:inset-2 max-lg:z-10">
      <div className="flex items-center justify-between gap-2 p-3">
        <div className="flex min-w-0 gap-1 overflow-x-auto p-0.5">
          {files.map(({ path }) => (
            <button
              key={path}
              type="button"
              aria-pressed={path === change.path}
              title={path}
              onClick={() => setSelectedPath(path)}
              className={`shrink-0 rounded-small px-4 py-2 text-detail font-medium ${path === change.path ? "bg-bubble" : "text-ink-muted hover:text-ink"}`}
            >
              {getFileName(path)}
            </button>
          ))}
        </div>
        <button type="button" onClick={onClose} aria-label="Close change" className="rounded-small p-2 text-ink-muted hover:text-ink">
          <X size={18} aria-hidden="true" />
        </button>
      </div>
      <p className="flex gap-4 border-b border-line px-6 pt-1 pb-4 font-mono text-detail text-ink-muted">
        <span className="min-w-0 flex-1 wrap-anywhere">{revealHiddenCharacters(change.path)}</span>
        <span className="text-success">+{change.diff.added}</span>
        <span className="text-danger">-{change.diff.removed}</span>
      </p>
      {change.diff.truncated && (
        <p role="alert" className="border-b border-line px-6 py-3 text-detail text-attention">
          This change is large and only part of it is shown here. Check the file before approving.
        </p>
      )}
      <div tabIndex={0} role="region" aria-label="Code" className="min-h-0 flex-1 overflow-auto py-3 font-mono text-detail">
        <ol className="w-max min-w-full">
          {change.diff.lines.map((line, index) => {
            const style = LINE_STYLES[line.kind];
            return (
              <li key={index} className={`flex h-7 items-center pr-6 ${style.row}`}>
                <span className="w-14 shrink-0 text-right text-label text-ink-muted">{line.number}</span>
                <span aria-hidden="true" className={`w-9 shrink-0 text-center ${style.signClass}`}>
                  {style.sign}
                </span>
                <code className="whitespace-pre">
                  {style.label && <span className="sr-only">{style.label}</span>}
                  {line.kind === "skipped" ? "⋯" : revealHiddenCharacters(line.text)}
                </code>
              </li>
            );
          })}
        </ol>
      </div>
    </aside>
  );
}
