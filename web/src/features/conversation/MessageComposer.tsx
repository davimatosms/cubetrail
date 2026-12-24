import { ArrowUp, Square } from "lucide-react";
import { useState, type FormEvent, type KeyboardEvent } from "react";

interface MessageComposerProps {
  agentName: string;
  isBusy: boolean;
  /** Devolve false quando a mensagem não saiu, para o texto não se perder. */
  onSend: (text: string) => Promise<boolean>;
  onStop: () => void;
}

export function MessageComposer({ agentName, isBusy, onSend, onStop }: MessageComposerProps) {
  const [draft, setDraft] = useState("");
  const [isSending, setIsSending] = useState(false);
  const canSend = draft.trim() !== "" && !isSending;

  async function send() {
    if (!canSend) return;
    setIsSending(true);
    const wasSent = await onSend(draft.trim());
    setIsSending(false);
    if (wasSent) setDraft("");
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    void send();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    // Durante a composição de acentos, Enter confirma a letra e não a mensagem.
    if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
    event.preventDefault();
    void send();
  }

  return (
    <form onSubmit={handleSubmit} className="px-4 pt-2 pb-4">
      <div className="flex items-end gap-2 rounded-[26px] border border-line bg-card py-2 pr-2 pl-5 focus-within:border-ink-muted">
        <textarea
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onKeyDown={handleKeyDown}
          rows={1}
          aria-label={`Message ${agentName}`}
          placeholder={`Message ${agentName}`}
          className="field-sizing-content max-h-48 min-h-9 flex-1 resize-none bg-transparent py-2 leading-5 outline-none placeholder:text-ink-muted"
        />
        {isBusy && (
          <button type="button" onClick={onStop} aria-label="Stop answer" className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas">
            <Square size={14} fill="currentColor" aria-hidden="true" />
          </button>
        )}
        {(!isBusy || draft.trim() !== "") && (
          <button type="submit" disabled={!canSend} aria-label={isBusy ? "Add to queue" : "Send message"} className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas disabled:opacity-40">
            <ArrowUp size={18} aria-hidden="true" />
          </button>
        )}
      </div>
    </form>
  );
}
