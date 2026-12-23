import { ArrowUp } from "lucide-react";
import { useState, type FormEvent, type KeyboardEvent } from "react";

interface MessageComposerProps {
  agentName: string;
  onSend: (text: string) => void;
}

export function MessageComposer({ agentName, onSend }: MessageComposerProps) {
  const [draft, setDraft] = useState("");
  const isDraftEmpty = draft.trim() === "";

  function sendDraft() {
    if (isDraftEmpty) return;
    onSend(draft);
    setDraft("");
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    sendDraft();
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    // isComposing evita enviar no Enter que confirma um acento ou caractere composto.
    const shouldSend = event.key === "Enter" && !event.shiftKey && !event.nativeEvent.isComposing;
    if (!shouldSend) return;
    event.preventDefault();
    sendDraft();
  }

  return (
    <div className="p-4 pt-2">
      <form onSubmit={handleSubmit} className="flex items-end gap-2 rounded-[26px] border border-line bg-card py-2 pr-2 pl-5 focus-within:border-ink-muted">
        <textarea
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onKeyDown={handleKeyDown}
          rows={1}
          aria-label={`Mensagem para ${agentName}`}
          placeholder={`Mensagem para ${agentName}`}
          className="field-sizing-content max-h-40 min-h-9 flex-1 resize-none bg-transparent py-1.5 leading-6 outline-none placeholder:text-ink-muted"
        />
        <button type="submit" disabled={isDraftEmpty} aria-label="Enviar" className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-ink-inverse disabled:opacity-40">
          <ArrowUp size={18} aria-hidden="true" />
        </button>
      </form>
      <p className="mt-2 text-center text-xs text-ink-muted">Versão de demonstração: os agentes ainda não respondem.</p>
    </div>
  );
}
