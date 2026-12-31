import { useMutation } from "@tanstack/react-query";
import { useEffect, useId, useRef, useState, type ReactNode } from "react";
import { hasErrorCode, request } from "../../api/client";
import { useSettings } from "../../api/settings";
import type { Thread } from "../../domain/conversation";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { TextArea } from "../../shared/ui/TextArea";

const FILE_NAME = "HANDOFF.md";

interface Handoff {
  content: string;
  hidden_keys: number;
}

/** Escreve o contexto da conversa para outro app. Nada é gravado antes de a pessoa ler. */
export function ExportContextDialog({ thread, onClose }: { thread: Thread; onClose: () => void }) {
  const { data: settings } = useSettings();
  const [text, setText] = useState("");
  const [downloadedText, setDownloadedText] = useState("");
  const [isReplacing, setIsReplacing] = useState(false);
  const [isLeaving, setIsLeaving] = useState(false);
  const noteId = useId();
  const writing = useRef<AbortController>(null);
  useEffect(() => () => writing.current?.abort(), []);

  const write = useMutation({
    mutationFn: () => {
      writing.current = new AbortController();
      return request<Handoff>("POST", `/threads/${thread.id}/handoff`, undefined, writing.current.signal);
    },
    onSuccess: ({ content }) => setText(content),
  });
  const save = useMutation({
    mutationFn: (replace: boolean) => request("PUT", "/project/handoff", { thread_id: thread.id, content: text, replace }),
    onSuccess: onClose,
    onError: (error) => setIsReplacing(hasErrorCode(error, "file_exists")),
  });

  function handleDownload() {
    download(text);
    setDownloadedText(text);
  }

  /** O texto só existe aqui, então fechar pergunta antes. Numa pergunta, fechar volta ao texto. */
  function handleClose() {
    if (isLeaving) return setIsLeaving(false);
    if (isReplacing) return setIsReplacing(false);
    if (text.trim() === "" || text === downloadedText) return onClose();
    setIsLeaving(true);
  }

  // Cada etapa tem a sua chave, para o foco ir ao lugar certo quando ela aparece.
  function renderStep() {
    if (write.isPending) {
      return (
        <Actions key="writing">
          <Button variant="secondary" onClick={onClose} autoFocus>
            Cancel
          </Button>
        </Actions>
      );
    }
    if (write.isError) {
      return (
        <div key="error" className="flex flex-col gap-4">
          <ErrorNotice error={hasErrorCode(write.error, "internal") ? new Error("Could not write the text. Nothing was saved.") : write.error} />
          <Actions>
            <Button variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button onClick={() => write.mutate()} autoFocus>
              Try again
            </Button>
          </Actions>
        </div>
      );
    }
    if (!write.data) {
      return (
        <div key="start" className="flex flex-col gap-4">
          <p className="text-ink-muted">Creates a {FILE_NAME} with the goal, decisions and next steps, so another app can continue this work.</p>
          <p className="text-ink-muted">It leaves out permissions, accounts and models. Writing it uses one request to your AI.</p>
          <Actions>
            <Button variant="secondary" onClick={onClose}>
              Cancel
            </Button>
            <Button onClick={() => write.mutate()} autoFocus>
              Write it
            </Button>
          </Actions>
        </div>
      );
    }
    if (isLeaving) {
      return (
        <div key="leave" className="flex flex-col gap-4">
          <p className="text-ink-muted">You did not save or download it. Writing it again uses another request to your AI.</p>
          <Actions>
            <Button variant="secondary" onClick={() => setIsLeaving(false)} autoFocus>
              Keep it
            </Button>
            <Button variant="danger" onClick={onClose}>
              Discard
            </Button>
          </Actions>
        </div>
      );
    }
    if (isReplacing) {
      return (
        <div key="replace" className="flex flex-col gap-4">
          <p className="text-ink-muted">The project already has this file. Its current text will be lost.</p>
          <Actions>
            <Button variant="secondary" disabled={save.isPending} onClick={() => setIsReplacing(false)} autoFocus>
              Back
            </Button>
            <Button variant="danger" disabled={save.isPending} onClick={() => save.mutate(true)}>
              Replace
            </Button>
          </Actions>
        </div>
      );
    }
    const isBlank = text.trim() === "";
    return (
      <div key="read" className="flex flex-col gap-4">
        {write.data.hidden_keys > 0 ? (
          <p id={noteId} className="rounded-card border border-line bg-card px-4 py-3">
            {describeHiddenKeys(write.data.hidden_keys)} Others may remain, so read the text.
          </p>
        ) : (
          <p id={noteId} className="text-ink-muted">
            Read it before you save. Remove anything private.
          </p>
        )}
        <TextArea label={FILE_NAME} aria-describedby={noteId} value={text} readOnly={save.isPending} onChange={(event) => setText(event.target.value)} autoFocus />
        {save.isError && !hasErrorCode(save.error, "file_exists") && <ErrorNotice error={save.error} />}
        <Actions>
          <Button variant="secondary" disabled={isBlank} onClick={handleDownload}>
            Download
          </Button>
          {settings?.project_dir && (
            <Button disabled={isBlank || save.isPending} onClick={() => save.mutate(false)}>
              Save to project
            </Button>
          )}
        </Actions>
      </div>
    );
  }

  const title = isLeaving ? "Discard this text?" : isReplacing ? `Replace ${FILE_NAME}?` : "Export context";
  return (
    <Dialog title={title} onClose={handleClose}>
      {/* Sempre na tela, porque o leitor de tela só avisa o que muda num lugar que já existe. */}
      <p role="status" className={write.isPending ? "text-ink-muted" : "sr-only"}>
        {write.isPending && `Writing ${FILE_NAME}…`}
      </p>
      {renderStep()}
    </Dialog>
  );
}

function Actions({ children }: { children: ReactNode }) {
  return <div className="flex flex-wrap justify-end gap-2">{children}</div>;
}

function describeHiddenKeys(count: number): string {
  return count === 1 ? "1 possible key was hidden." : `${count} possible keys were hidden.`;
}

function download(text: string) {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(new Blob([text], { type: "text/markdown" }));
  link.download = FILE_NAME;
  link.click();
  // O navegador lê o endereço depois do clique.
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
}
