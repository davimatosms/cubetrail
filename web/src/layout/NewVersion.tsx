import { Download } from "lucide-react";
import { useCallback, useRef, useState } from "react";
import { useDownloadUpdate, useInstallUpdate, type NewerVersion, type UpdateState } from "../api/version";
import { ErrorNotice } from "../shared/feedback/Notice";
import { Button } from "../shared/ui/Button";
import { Dialog } from "../shared/ui/Dialog";

const CARD = "relative mb-2 flex w-full items-center gap-3.5 rounded-field border border-line bg-card px-3 py-2.5 text-left max-md:justify-center";
const MEGABYTE = 1_000_000;

interface NewVersionProps {
  newer: NewerVersion;
  update: UpdateState;
  /** Nomes de quem está no meio de uma tarefa. */
  workingAgents: string[];
}

/** O cartão da barra lateral que avisa da versão nova e, no app do Mac, a instala. */
export function NewVersion({ newer, update, workingAgents }: NewVersionProps) {
  const download = useDownloadUpdate();
  const install = useInstallUpdate();
  const [isConfirming, setIsConfirming] = useState(false);
  const cardRef = useKeptFocus();
  // Um segundo clique pode vir antes de a tela mostrar que o pedido começou.
  const isAsking = useRef(false);

  if (update.stage === "failed" || download.error || !newer.can_install) {
    const hasFailed = newer.can_install;
    return (
      <a ref={cardRef} href={newer.url} target="_blank" rel="noreferrer" className={`${CARD} hover:bg-selected`}>
        {hasFailed ? <CardContent title="Update failed" detail="Download from the site" isDanger /> : <CardContent title="New version" detail={`Download ${newer.version}`} hasDot />}
      </a>
    );
  }
  if (update.stage === "downloading") {
    const percent = update.total ? Math.round((update.done / update.total) * 100) : 0;
    return (
      <div ref={cardRef} tabIndex={-1} role="group" aria-label={`Downloading ${newer.version}`} className={`${CARD} md:pb-5`}>
        <CardContent title={`Downloading ${newer.version}`} detail={`${Math.floor(update.done / MEGABYTE)} of ${Math.ceil(update.total / MEGABYTE)} MB`} percent={percent} />
      </div>
    );
  }
  if (update.stage === "") {
    const startDownload = () => {
      if (isAsking.current) return;
      isAsking.current = true;
      download.mutate(undefined, { onSettled: () => (isAsking.current = false) });
    };
    return (
      <button ref={cardRef} type="button" aria-disabled={download.isPending} onClick={startDownload} className={`${CARD} hover:bg-selected`}>
        <CardContent title="New version" detail={`Update to ${newer.version}`} hasDot />
      </button>
    );
  }
  const isWaiting = update.stage === "waiting";
  const isRestarting = install.isPending || update.stage === "restarting";
  const restart = (now: boolean) => {
    if (isAsking.current || isRestarting) return;
    isAsking.current = true;
    install.mutate(now, { onSuccess: () => setIsConfirming(false), onSettled: () => (isAsking.current = false) });
  };
  const askToRestart = () => {
    if (isRestarting) return;
    if (workingAgents.length > 0 || isWaiting) setIsConfirming(true);
    else restart(false);
  };
  return (
    <>
      <button
        ref={cardRef}
        type="button"
        aria-disabled={isRestarting}
        onClick={askToRestart}
        className={`${CARD} hover:bg-selected`}
      >
        <CardContent title="Restart to update" detail={isWaiting ? "Waiting for the agents" : `${newer.version} is ready`} hasDot />
      </button>
      {install.error && !isConfirming ? <ErrorNotice error={install.error} /> : null}
      {isConfirming && (
        <Dialog title={describeWork(workingAgents)} onClose={() => setIsConfirming(false)}>
          <p className="text-ink-muted">Restarting now stops the current task. CubeTrail can wait and restart when no agent is working.</p>
          {install.error ? <ErrorNotice error={install.error} /> : null}
          <div className="flex flex-wrap justify-end gap-3">
            <Button variant="secondary" onClick={() => setIsConfirming(false)}>
              Cancel
            </Button>
            <Button variant="secondary" aria-disabled={isRestarting} onClick={() => restart(true)}>
              Restart now
            </Button>
            <Button aria-disabled={isRestarting} onClick={() => restart(false)}>
              Restart when done
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}

/** Para o `ref` de cartões que se substituem: se o foco estava no que saiu, vai para o que entrou. */
function useKeptFocus() {
  const hadFocus = useRef(false);
  return useCallback((card: HTMLElement | null) => {
    if (!card) return;
    if (hadFocus.current) card.focus();
    // O React chama isto antes de tirar o cartão da página, quando ele ainda tem o foco.
    return () => {
      hadFocus.current = document.activeElement === card;
    };
  }, []);
}

function describeWork(agents: string[]) {
  if (agents.length === 0) return "Restart CubeTrail";
  return agents.length === 1 ? `${agents[0]} is still working` : `${agents.length} agents are still working`;
}

interface CardContentProps {
  title: string;
  detail: string;
  percent?: number;
  hasDot?: boolean;
  isDanger?: boolean;
}

function CardContent({ title, detail, percent, hasDot, isDanger }: CardContentProps) {
  return (
    <>
      <Download size={20} aria-hidden="true" className={`shrink-0 ${isDanger ? "text-danger" : "text-news"}`} />
      <span className="min-w-0 flex-1 max-md:sr-only">
        <span className="block font-medium text-ink">{title}</span> <span className={`block text-label ${isDanger ? "text-danger" : "text-ink-muted"}`}>{detail}</span>
      </span>
      {percent !== undefined && (
        <span role="progressbar" aria-label={title} aria-valuenow={percent} className="absolute right-3 bottom-2 left-11.5 h-1 rounded-full bg-control max-md:right-2.5 max-md:bottom-1 max-md:left-2.5">
          <span className="block h-full rounded-full bg-news" style={{ width: `${percent}%` }} />
        </span>
      )}
      {hasDot && <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-news max-md:absolute max-md:top-1.5 max-md:right-3" />}
    </>
  );
}
