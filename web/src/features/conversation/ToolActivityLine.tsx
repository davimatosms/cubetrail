import { Check, CircleSlash, LoaderCircle, X, type LucideIcon } from "lucide-react";
import type { ToolActivityStatus } from "../../domain/timeline";

const STATUS: Record<ToolActivityStatus, { Icon: LucideIcon; className: string; label: string }> = {
  running: { Icon: LoaderCircle, className: "animate-spin motion-reduce:animate-none", label: "in progress" },
  complete: { Icon: Check, className: "text-success", label: "done" },
  failed: { Icon: X, className: "text-danger", label: "failed" },
  interrupted: { Icon: CircleSlash, className: "", label: "interrupted" },
};

export function ToolActivityLine({ text, status, output }: { text: string; status: ToolActivityStatus; output?: string }) {
  const { Icon, className, label } = STATUS[status];
  const line = (
    <>
      <Icon size={16} aria-hidden="true" className={`shrink-0 ${className}`} />
      <span className="min-w-0 truncate">{text}</span>
      <span className="sr-only">, {label}</span>
    </>
  );
  if (!output) return <p className="flex max-w-full items-center gap-2 pl-4 text-detail text-ink-muted">{line}</p>;
  return (
    <details className="max-w-full pl-4 text-detail text-ink-muted">
      <summary className="flex cursor-pointer list-none items-center gap-2 rounded-small hover:text-ink">{line}</summary>
      <pre className="mt-2 max-h-72 overflow-auto rounded-field bg-canvas p-3 font-mono text-label whitespace-pre-wrap wrap-anywhere">{output}</pre>
    </details>
  );
}
