import { ArrowUp, Plus, Square } from "lucide-react";
import { useEffect, useRef, useState, type ClipboardEvent, type FormEvent, type KeyboardEvent, type RefObject } from "react";
import { useVision } from "../../api/attachments";
import { isPhone } from "../../domain/phone";
import type { Agent } from "../../domain/agent";
import { describeBlindness } from "../../domain/attachment";
import { ChosenFile } from "./AttachmentPreview";

interface MessageComposerProps {
  agent: Agent;
  initialDraft?: string;
  inputRef?: RefObject<HTMLTextAreaElement | null>;
  startsFocused?: boolean;
  files: File[];
  /** Por que algum arquivo escolhido ficou de fora. */
  fileProblem: string | null;
  onAttach: (files: File[]) => void;
  onRemoveFile: (file: File) => void;
  isBusy: boolean;
  isPlanMode: boolean;
  onPlanModeChange: (isOn: boolean) => void;
  /** Devolve false quando a mensagem não saiu, para o texto não se perder. */
  onSend: (text: string) => Promise<boolean>;
  onStop: () => void;
}

export function MessageComposer({ agent, initialDraft = "", inputRef, startsFocused, files, fileProblem, onAttach, onRemoveFile, isBusy, isPlanMode, onPlanModeChange, onSend, onStop }: MessageComposerProps) {
  const [draft, setDraft] = useState(initialDraft);
  const [isSending, setIsSending] = useState(false);
  const fileInput = useRef<HTMLInputElement>(null);
  useEffect(() => {
    const input = inputRef?.current;
    if (!startsFocused || !input) return;
    input.focus();
    // No fim, para a pessoa completar o texto.
    input.setSelectionRange(input.value.length, input.value.length);
  }, [inputRef, startsFocused]);
  const { data: vision } = useVision(agent.id, files.length > 0);
  const notice = fileProblem ?? describeBlindness(files, vision, agent.name);
  const hasContent = draft.trim() !== "" || files.length > 0;
  const canSend = hasContent && !isSending;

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

  function handlePaste(event: ClipboardEvent) {
    if (event.clipboardData.files.length === 0) return;
    event.preventDefault();
    onAttach([...event.clipboardData.files]);
  }

  function handleKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
    // Durante a composição de acentos, Enter confirma a letra e não a mensagem.
    if (event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
    event.preventDefault();
    void send();
  }

  return (
    <form onSubmit={handleSubmit} className="px-4 pt-2 pb-4">
      {files.length > 0 && (
        <ul aria-label="Attached files" className="flex flex-wrap items-end gap-3 pt-2 pb-3">
          {files.map((file, index) => (
            <ChosenFile key={`${index}-${file.name}`} file={file} onRemove={() => onRemoveFile(file)} />
          ))}
        </ul>
      )}
      {notice && (
        <p role="status" className="flex items-center gap-2 pb-3 text-[13px]">
          <span className="size-2 shrink-0 rounded-full bg-attention" aria-hidden="true" /> {notice}
        </p>
      )}
      <div className="flex items-end gap-2 rounded-[26px] border border-line bg-card p-2 focus-within:border-ink-muted">
        <input
          ref={fileInput}
          type="file"
          multiple
          hidden
          aria-label="Files to attach"
          onChange={(event) => {
            onAttach([...(event.target.files ?? [])]);
            event.target.value = ""; // Permite escolher de novo o mesmo arquivo.
          }}
        />
        {!isPhone() && (
          <>
            <button type="button" onClick={() => fileInput.current?.click()} aria-label="Attach files" title="Attach files" className="grid size-9 shrink-0 place-items-center rounded-full text-ink-muted hover:text-ink">
              <Plus size={20} aria-hidden="true" />
            </button>
            <button
              type="button"
              aria-pressed={isPlanMode}
              onClick={() => onPlanModeChange(!isPlanMode)}
              title="The agent only reads until you approve its plan"
              className={`h-9 shrink-0 rounded-full px-3 text-[13px] ${isPlanMode ? "bg-ink font-medium text-canvas" : "text-ink-muted hover:text-ink"}`}
            >
              Plan
            </button>
          </>
        )}
        <textarea
          ref={inputRef}
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onKeyDown={handleKeyDown}
          onPaste={handlePaste}
          rows={1}
          aria-label={`Message ${agent.name}`}
          placeholder={`Message ${agent.name}`}
          className="field-sizing-content max-h-48 min-h-9 flex-1 resize-none bg-transparent py-2 leading-5 outline-none placeholder:text-ink-muted"
        />
        {isBusy && (
          <button type="button" onClick={onStop} aria-label="Stop answer" className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas">
            <Square size={14} fill="currentColor" aria-hidden="true" />
          </button>
        )}
        {(!isBusy || hasContent) && (
          <button type="submit" disabled={!canSend} aria-label={isBusy ? "Add to queue" : "Send message"} className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas disabled:opacity-40">
            <ArrowUp size={18} aria-hidden="true" />
          </button>
        )}
      </div>
    </form>
  );
}
