import { ArrowUp, AudioLines, Mic, Plus, Square } from "lucide-react";
import { useEffect, useLayoutEffect, useRef, useState, type ClipboardEvent, type FormEvent, type KeyboardEvent, type RefObject } from "react";
import { useVision } from "../../api/attachments";
import { useChooseModel } from "../../api/team";
import { isPhone } from "../../domain/phone";
import type { Agent } from "../../domain/agent";
import { describeBlindness } from "../../domain/attachment";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { ChosenFile } from "./AttachmentPreview";
import { DictationLine } from "./DictationLine";
import { ModelPicker } from "./ModelPicker";
import { useDictation, type DictationLanguage } from "./useDictation";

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
  /** O modelo que escreveu a última resposta. */
  lastModel?: string;
  isPlanMode: boolean;
  onPlanModeChange: (isOn: boolean) => void;
  /** Devolve false quando a mensagem não saiu, para o texto não se perder. */
  onSend: (text: string) => Promise<boolean>;
  onStop: () => void;
}

export function MessageComposer({ agent, initialDraft = "", inputRef, startsFocused, files, fileProblem, onAttach, onRemoveFile, isBusy, lastModel, isPlanMode, onPlanModeChange, onSend, onStop }: MessageComposerProps) {
  const [draft, setDraft] = useState(initialDraft);
  const [isSending, setIsSending] = useState(false);
  const chooseModel = useChooseModel(agent.id);
  const fileInput = useRef<HTMLInputElement>(null);
  /** O rascunho em volta da fala, e onde ela termina. */
  const spoken = useRef({ before: "", after: "", end: 0 });
  const dictation = useDictation(writeSpoken);
  useEffect(() => {
    const input = inputRef?.current;
    // Ao trocar de conversa, o foco se perde com a tela anterior. Quem está em outro lugar continua lá.
    const isFocusLost = document.activeElement === document.body;
    if (!input || !(startsFocused || isFocusLost)) return;
    input.focus();
    // No fim, para a pessoa completar o texto.
    input.setSelectionRange(input.value.length, input.value.length);
  }, [inputRef, startsFocused]);
  const { data: vision } = useVision(agent.id, files.length > 0);
  const notice = fileProblem ?? describeBlindness(files, vision, agent.name);
  const hasContent = draft.trim() !== "" || files.length > 0;
  const canSend = hasContent && !isSending;

  // O React leva o cursor para o fim. A pessoa pode estar ditando no meio do texto.
  useLayoutEffect(() => {
    if (dictation.isOn) inputRef?.current?.setSelectionRange(spoken.current.end, spoken.current.end);
  }, [draft, dictation.isOn, inputRef]);

  function writeSpoken(text: string) {
    const { before, after } = spoken.current;
    const spaced = text && `${/\S$/.test(before) ? " " : ""}${text}${/^\S/.test(after) ? " " : ""}`;
    spoken.current.end = before.length + spaced.length;
    setDraft(before + spaced + after);
  }

  /** Também para trocar de idioma no meio: o que já foi dito fica. */
  function startDictation(language?: DictationLanguage) {
    const input = inputRef?.current;
    const start = input?.selectionStart ?? draft.length, end = input?.selectionEnd ?? draft.length;
    spoken.current = { before: draft.slice(0, start), after: draft.slice(end), end };
    input?.focus();
    dictation.start(language);
  }

  async function send() {
    if (!canSend) return;
    dictation.cancel(); // O que chegar depois não pode cair na próxima mensagem.
    inputRef?.current?.focus(); // O botão de enviar some enquanto o agente responde.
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

  function handleEscape(event: KeyboardEvent) {
    if (event.key !== "Escape" || !dictation.isOn) return;
    event.stopPropagation();
    dictation.finish();
  }

  return (
    <form onSubmit={handleSubmit} onKeyDown={handleEscape} className="px-4 pt-2 pb-4">
      {chooseModel.error && (
        <div className="pb-2">
          <ErrorNotice error={chooseModel.error} />
        </div>
      )}
      {files.length > 0 && (
        <ul aria-label="Attached files" className="flex flex-wrap items-end gap-3 pt-2 pb-3">
          {files.map((file, index) => (
            <ChosenFile key={`${index}-${file.name}`} file={file} onRemove={() => onRemoveFile(file)} />
          ))}
        </ul>
      )}
      {notice && (
        <p role="status" className="flex items-center gap-2 pb-3 text-detail">
          <span className="size-2 shrink-0 rounded-full bg-attention" aria-hidden="true" /> {notice}
        </p>
      )}
      <DictationLine dictation={dictation} onStart={startDictation} />
      <div className="flex items-end gap-2 rounded-large border border-line bg-card p-2 max-sm:gap-1 focus-within:border-ink-muted">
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
              className={`h-9 shrink-0 rounded-full px-3 text-detail max-sm:px-1.5 ${isPlanMode ? "bg-ink font-medium text-canvas" : "text-ink-muted hover:text-ink"}`}
            >
              Plan
            </button>
          </>
        )}
        <textarea
          ref={inputRef}
          value={draft}
          onChange={(event) => {
            dictation.cancel(); // Quem digita assume o texto.
            setDraft(event.target.value);
          }}
          onKeyDown={handleKeyDown}
          onPaste={handlePaste}
          rows={1}
          aria-label={`Message ${agent.name}`}
          placeholder={`Message ${agent.name}`}
          className="field-sizing-content max-h-48 min-h-9 flex-1 resize-none bg-transparent py-2 leading-5 outline-none placeholder:truncate placeholder:text-ink-muted"
        />
        {!isPhone() && <ModelPicker agent={agent} lastModel={lastModel} onChoose={(choice) => chooseModel.mutate(choice)} />}
        {dictation.isAvailable && (
          <button
            type="button"
            onClick={() => (dictation.isOn ? dictation.finish() : startDictation())}
            aria-label={dictation.isOn ? "Stop dictation" : "Dictate"}
            title={dictation.isOn ? "Stop dictation" : "Dictate"}
            className={`grid size-9 shrink-0 place-items-center rounded-full ${dictation.isOn ? "bg-control text-ink ring-2 ring-ink ring-inset" : "text-ink-muted hover:text-ink"}`}
          >
            {dictation.isOn ? <AudioLines size={18} aria-hidden="true" /> : <Mic size={18} aria-hidden="true" />}
          </button>
        )}
        {isBusy && (
          <button
            type="button"
            onClick={() => {
              inputRef?.current?.focus(); // Este botão some quando a resposta para.
              onStop();
            }}
            aria-label="Stop answer" className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas">
            <Square size={14} fill="currentColor" aria-hidden="true" />
          </button>
        )}
        {(!isBusy || hasContent) && (
          <button type="submit" disabled={!canSend} aria-label={isBusy ? "Add to queue" : "Send message"} className="grid size-9 shrink-0 place-items-center rounded-full bg-ink text-canvas">
            <ArrowUp size={18} aria-hidden="true" />
          </button>
        )}
      </div>
    </form>
  );
}
