import { ChevronRight, Square } from "lucide-react";
import { useState } from "react";
import { useBackgroundCommands, useBackgroundOutput, useStopBackground } from "../../api/background";
import { ErrorNotice } from "../../shared/feedback/Notice";

/** Comandos que continuam rodando depois da resposta, acima do campo de texto. */
export function BackgroundCommands({ threadId }: { threadId: string }) {
  const { data: commands = [] } = useBackgroundCommands(threadId);
  const { mutate: stop, isPending, error } = useStopBackground(threadId);
  const [openId, setOpenId] = useState<string | null>(null);
  const running = commands.filter((command) => command.running);
  if (running.length === 0) return null;

  return (
    <section aria-label="Commands in the background" className="mx-4 mt-2 max-h-72 overflow-y-auto rounded-card border border-line px-2 py-1.5 text-detail">
      <div className="flex items-center justify-between px-2 py-1 text-label text-ink-muted">
        <p>Running in the background</p>
        {running.length > 1 && (
          <button type="button" disabled={isPending} onClick={() => stop(running.map(({ id }) => id))} className="hover:text-ink">
            Stop all
          </button>
        )}
      </div>
      <ul>
        {running.map(({ id, command }) => (
          <li key={id}>
            <div className="flex items-center gap-1">
              <button
                type="button"
                aria-expanded={openId === id}
                onClick={() => setOpenId(openId === id ? null : id)}
                className="flex min-w-0 flex-1 items-center gap-1.5 rounded-small px-2 py-1.5 text-left hover:bg-card"
              >
                <ChevronRight size={14} aria-hidden="true" className={`shrink-0 text-ink-muted ${openId === id ? "rotate-90" : ""}`} />
                <span className="truncate font-mono text-label" title={command}>{command}</span>
              </button>
              <button
                type="button"
                aria-label={`Stop ${command}`}
                disabled={isPending}
                onClick={() => stop([id])}
                className="flex shrink-0 items-center gap-1.5 rounded-small px-2 py-1.5 text-ink-muted hover:bg-card hover:text-ink"
              >
                <Square size={12} aria-hidden="true" /> Stop
              </button>
            </div>
            {openId === id && <CommandOutput threadId={threadId} commandId={id} />}
          </li>
        ))}
      </ul>
      {error && <ErrorNotice error={error} />}
    </section>
  );
}

function CommandOutput({ threadId, commandId }: { threadId: string; commandId: string }) {
  const { data: output } = useBackgroundOutput(threadId, commandId);
  return (
    <pre className="mx-2 mb-1.5 flex max-h-44 flex-col-reverse overflow-auto rounded-small bg-canvas px-3 py-2 font-mono text-label whitespace-pre-wrap wrap-anywhere">
      <code>{output || "No output yet"}</code>
    </pre>
  );
}
