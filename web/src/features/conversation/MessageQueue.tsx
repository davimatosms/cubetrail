import { CornerDownRight, Paperclip, Pencil, X } from "lucide-react";
import { useState, type FormEvent } from "react";
import { useChangeQueue, useQueue } from "../../api/queue";
import type { QueuedMessage, Thread } from "../../domain/conversation";
import { ErrorNotice } from "../../shared/feedback/Notice";

/** Mensagens escritas enquanto o agente trabalha, acima do campo de texto. */
export function MessageQueue({ thread }: { thread: Thread }) {
  const { data: queued = [] } = useQueue(thread.id);
  const { mutate, error } = useChangeQueue(thread.id);
  const [editingId, setEditingId] = useState<string | null>(null);
  if (queued.length === 0) return null;

  return (
    <section aria-label="Queued messages" className="mx-4 mt-2 max-h-56 overflow-y-auto rounded-card border border-line px-2 py-1.5 text-detail">
      <p className="px-2 py-1 text-label text-ink-muted">{thread.busy ? "Next in line" : "Paused. Send a message to continue"}</p>
      <ul>
        {queued.map((message) => (
          <li key={message.id}>
            {editingId === message.id ? (
              <QueuedMessageForm
                message={message}
                onSave={(content) => mutate({ kind: "edit", id: message.id, content }, { onSuccess: () => setEditingId(null) })}
                onCancel={() => setEditingId(null)}
              />
            ) : (
              <div className="flex items-center gap-1 pl-2">
                <span className="min-w-0 flex-1 truncate" title={message.content}>
                  {message.content || message.attachments?.map(({ name }) => name).join(", ")}
                </span>
                {message.attachments && message.content && (
                  <span className="flex shrink-0 items-center gap-1 text-label text-ink-muted" title={message.attachments.map(({ name }) => name).join(", ")}>
                    <Paperclip size={12} aria-hidden="true" /> {message.attachments.length}
                    <span className="sr-only">attached</span>
                  </span>
                )}
                {message.steer ? (
                  <span className="shrink-0 px-2 text-label text-ink-muted">After this step</span>
                ) : (
                  <button type="button" onClick={() => mutate({ kind: "send", id: message.id })} className="flex shrink-0 items-center gap-1.5 rounded-small px-2 py-1.5 text-ink-muted hover:bg-card hover:text-ink">
                    <CornerDownRight size={14} aria-hidden="true" /> Send now
                  </button>
                )}
                <QueueAction label="Edit queued message" Icon={Pencil} onClick={() => setEditingId(message.id)} />
                <QueueAction label="Remove from queue" Icon={X} onClick={() => mutate({ kind: "drop", id: message.id })} />
              </div>
            )}
          </li>
        ))}
      </ul>
      {error && <ErrorNotice error={error} />}
    </section>
  );
}

function QueueAction({ label, Icon, onClick }: { label: string; Icon: typeof X; onClick: () => void }) {
  return (
    <button type="button" aria-label={label} title={label} onClick={onClick} className="shrink-0 rounded-small p-2 text-ink-muted hover:bg-card hover:text-ink">
      <Icon size={14} aria-hidden="true" />
    </button>
  );
}

function QueuedMessageForm({ message, onSave, onCancel }: { message: QueuedMessage; onSave: (content: string) => void; onCancel: () => void }) {
  const [content, setContent] = useState(message.content);

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    if (content.trim()) onSave(content.trim());
  }

  return (
    <form onSubmit={handleSubmit} className="flex items-end gap-1 p-1">
      <textarea
        autoFocus
        aria-label="Queued message"
        value={content}
        onChange={(event) => setContent(event.target.value)}
        onKeyDown={(event) => event.key === "Escape" && onCancel()}
        className="field-sizing-content max-h-32 min-h-9 flex-1 resize-none rounded-small bg-card px-2 py-2 outline-none"
      />
      <button type="submit" disabled={!content.trim()} className="rounded-small px-2 py-2 hover:bg-card">
        Save
      </button>
      <button type="button" onClick={onCancel} className="rounded-small px-2 py-2 text-ink-muted hover:bg-card hover:text-ink">
        Cancel
      </button>
    </form>
  );
}
