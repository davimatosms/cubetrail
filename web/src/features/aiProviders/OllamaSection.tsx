import { Bot, Download, HardDrive, Trash2 } from "lucide-react";
import { useState } from "react";
import { useOllama, useOllamaDownloads, useOllamaModels, useProviderAction, type OllamaDownload } from "../../api/aiProviders";
import { request } from "../../api/client";
import { useAgents } from "../../api/conversations";
import { useSettings } from "../../api/settings";
import type { Agent } from "../../domain/agent";
import { formatBytes, type ModelChoice } from "../../domain/models";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow } from "../../shared/ui/Card";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { DownloadModelDialog } from "./DownloadModelDialog";

/** Opção secundária, recolhida: a prioridade é a conta que a pessoa já tem. */
export function OllamaSection() {
  return (
    <details className="group rounded-panel border border-line bg-card px-5">
      <summary className="cursor-pointer list-none rounded-panel">
        <CardRow Icon={HardDrive} title="Local models" description="Optional, runs on your own computer with Ollama">
          <span aria-hidden="true" className="text-section text-ink-muted transition-transform group-open:rotate-90">
            ›
          </span>
        </CardRow>
      </summary>
      <div className="divide-y divide-line border-t border-line">
        <OllamaRows />
      </div>
    </details>
  );
}

function OllamaRows() {
  const { data: status, error, refetch } = useOllama();
  const models = useOllamaModels();
  const { data: downloads = [] } = useOllamaDownloads();
  const { data: agents = [] } = useAgents();
  const { data: settings } = useSettings();
  const install = useProviderAction(() => request("POST", "/ollama/install"));
  const remove = useProviderAction((model: string) => request("POST", "/ollama/models/delete", { model }));
  const [isChoosing, setIsChoosing] = useState(false);
  const [removing, setRemoving] = useState<string | null>(null);
  const failure = error ?? install.error ?? models.error;

  if (!status) return failure ? <RowError error={failure} /> : <CardRow Icon={Bot} title="Ollama" description="Checking" />;
  if (status.state !== "ready") {
    return (
      <>
        <CardRow
          Icon={Bot}
          title={status.state === "stopped" ? "Ollama is closed" : "Ollama is not installed"}
          description={status.state === "stopped" ? "Open Ollama to use your models." : "Runs AI models on your own computer, for free."}
        >
          {status.state === "stopped" ? (
            <Button variant="secondary" onClick={() => void refetch()}>
              Check again
            </Button>
          ) : (
            <Button onClick={() => install.mutate()}>Install Ollama</Button>
          )}
        </CardRow>
        {failure && <RowError error={failure} />}
      </>
    );
  }

  const installed = models.data ?? [];
  return (
    <>
      <CardRow Icon={Bot} title="Ollama" isConnected description={`Running, ${installed.length} ${installed.length === 1 ? "model installed" : "models installed"}`} />
      {installed.map(({ name, size_bytes }) => (
        <CardRow key={name} title={<span className="font-mono text-detail">{name}</span>} description={describeUse(name, agents, [settings?.simple_model, settings?.complex_model])}>
          <span className="text-detail text-ink-muted">{formatBytes(size_bytes)}</span>
          <button type="button" aria-label={`Delete ${name}`} title="Delete model" onClick={() => setRemoving(name)} className="rounded-small p-2 text-ink-muted hover:text-danger">
            <Trash2 size={16} aria-hidden="true" />
          </button>
        </CardRow>
      ))}
      {downloads.map((download) => (
        <DownloadRow key={download.model} download={download} />
      ))}
      <CardRow Icon={Download} title={installed.length > 0 ? "Install another model" : "Choose a model to get started"}>
        <Button variant={installed.length > 0 ? "secondary" : "primary"} onClick={() => setIsChoosing(true)}>
          Choose
        </Button>
      </CardRow>
      {failure && <RowError error={failure} />}
      {isChoosing && <DownloadModelDialog installed={installed.map(({ name }) => name)} onClose={() => setIsChoosing(false)} />}
      {removing && (
        <ConfirmDialog
          title={`Delete ${removing}?`}
          confirmLabel="Delete"
          isWorking={remove.isPending}
          error={remove.error}
          onConfirm={() => remove.mutate(removing, { onSuccess: () => setRemoving(null) })}
          onClose={() => {
            remove.reset();
            setRemoving(null);
          }}
        >
          The model leaves your computer. To use it again, you will have to download it again.
        </ConfirmDialog>
      )}
    </>
  );
}

function DownloadRow({ download }: { download: OllamaDownload }) {
  const cancel = useProviderAction(() => request("POST", "/ollama/downloads/cancel", { model: download.model }));
  const retry = useProviderAction(() => request("POST", "/ollama/downloads", { model: download.model }));
  const hasSize = download.total_bytes > 0;

  if (download.status === "failed") {
    return (
      <CardRow title={<span className="font-mono text-detail">{download.model}</span>} description={<span className="text-danger">{download.error || "The download failed"}</span>}>
        <Button variant="secondary" onClick={() => retry.mutate()}>
          Try again
        </Button>
      </CardRow>
    );
  }
  return (
    <CardRow
      title={<span className="font-mono text-detail">{download.model}</span>}
      description={
        <>
          {hasSize ? `Downloading, ${formatBytes(download.completed_bytes)} of ${formatBytes(download.total_bytes)}` : "Preparing the download"}
          <progress
            aria-label={`Download of ${download.model}`}
            value={hasSize ? download.completed_bytes : undefined}
            max={hasSize ? download.total_bytes : undefined}
            className="mt-2 block h-1.5 w-full accent-success"
          />
        </>
      }
    >
      <Button variant="secondary" onClick={() => cancel.mutate()}>
        Cancel
      </Button>
    </CardRow>
  );
}

function describeUse(model: string, agents: Agent[], defaults: (ModelChoice | undefined)[]): string {
  const users = agents.filter((agent) => agent.provider === "ollama" && agent.model === model).map(({ name }) => name);
  if (defaults.some((choice) => choice?.provider === "ollama" && choice.model === model)) users.unshift("Default model");
  return users.length > 0 ? new Intl.ListFormat("en-US").format(users) : "Not in use";
}

function RowError({ error }: { error: unknown }) {
  return (
    <div className="py-3">
      <ErrorNotice error={error} />
    </div>
  );
}
