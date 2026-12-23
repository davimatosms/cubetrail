import { Bot, Download, Trash2 } from "lucide-react";
import { useState } from "react";
import { useOllama, useOllamaDownloads, useOllamaModels, useProviderAction, type OllamaDownload } from "../../api/aiProviders";
import { request } from "../../api/client";
import { useAgents } from "../../api/conversations";
import { useSettings } from "../../api/settings";
import type { Agent } from "../../domain/agent";
import { formatBytes, type ModelChoice } from "../../domain/models";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { DownloadModelDialog } from "./DownloadModelDialog";

export function OllamaSection() {
  return (
    <CardSection title="No seu computador">
      <OllamaRows />
    </CardSection>
  );
}

export function OllamaRows() {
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

  if (!status) return failure ? <RowError error={failure} /> : <CardRow Icon={Bot} title="Ollama" description="Verificando" />;
  if (status.state !== "ready") {
    return (
      <>
        <CardRow
          Icon={Bot}
          title={status.state === "stopped" ? "Ollama está fechado" : "Ollama não instalado"}
          description={status.state === "stopped" ? "Abra o Ollama para usar seus modelos." : "Roda modelos de IA no próprio computador, de graça."}
        >
          {status.state === "stopped" ? (
            <Button variant="secondary" onClick={() => void refetch()}>
              Verificar de novo
            </Button>
          ) : (
            <Button onClick={() => install.mutate()}>Instalar Ollama</Button>
          )}
        </CardRow>
        {failure && <RowError error={failure} />}
      </>
    );
  }

  const installed = models.data ?? [];
  return (
    <>
      <CardRow Icon={Bot} title="Ollama" isConnected description={`Rodando, ${installed.length} ${installed.length === 1 ? "modelo instalado" : "modelos instalados"}`} />
      {installed.map(({ name, size_bytes }) => (
        <CardRow key={name} title={<span className="font-mono text-[13px]">{name}</span>} description={describeUse(name, agents, [settings?.simple_model, settings?.complex_model])}>
          <span className="text-[13px] text-ink-muted">{formatBytes(size_bytes)}</span>
          <button type="button" aria-label={`Apagar ${name}`} title="Apagar modelo" onClick={() => setRemoving(name)} className="rounded-lg p-2 text-ink-muted hover:text-danger">
            <Trash2 size={16} aria-hidden="true" />
          </button>
        </CardRow>
      ))}
      {downloads.map((download) => (
        <DownloadRow key={download.model} download={download} />
      ))}
      <CardRow Icon={Download} title={installed.length > 0 ? "Instalar outro modelo" : "Escolha um modelo para começar"}>
        <Button variant={installed.length > 0 ? "secondary" : "primary"} onClick={() => setIsChoosing(true)}>
          Escolher
        </Button>
      </CardRow>
      {failure && <RowError error={failure} />}
      {isChoosing && <DownloadModelDialog installed={installed.map(({ name }) => name)} onClose={() => setIsChoosing(false)} />}
      {removing && (
        <ConfirmDialog
          title={`Apagar ${removing}?`}
          confirmLabel="Apagar"
          isWorking={remove.isPending}
          error={remove.error}
          onConfirm={() => remove.mutate(removing, { onSuccess: () => setRemoving(null) })}
          onClose={() => {
            remove.reset();
            setRemoving(null);
          }}
        >
          O modelo sai do seu computador. Para usar de novo, será preciso baixar outra vez.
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
      <CardRow title={<span className="font-mono text-[13px]">{download.model}</span>} description={<span className="text-danger">{download.error || "O download falhou"}</span>}>
        <Button variant="secondary" onClick={() => retry.mutate()}>
          Tentar de novo
        </Button>
      </CardRow>
    );
  }
  return (
    <CardRow
      title={<span className="font-mono text-[13px]">{download.model}</span>}
      description={
        <>
          {hasSize ? `Baixando, ${formatBytes(download.completed_bytes)} de ${formatBytes(download.total_bytes)}` : "Preparando o download"}
          <progress
            aria-label={`Download de ${download.model}`}
            value={hasSize ? download.completed_bytes : undefined}
            max={hasSize ? download.total_bytes : undefined}
            className="mt-2 block h-1.5 w-full accent-success"
          />
        </>
      }
    >
      <Button variant="secondary" onClick={() => cancel.mutate()}>
        Cancelar
      </Button>
    </CardRow>
  );
}

function describeUse(model: string, agents: Agent[], defaults: (ModelChoice | undefined)[]): string {
  const users = agents.filter((agent) => agent.provider === "ollama" && agent.model === model).map(({ name }) => name);
  if (defaults.some((choice) => choice?.provider === "ollama" && choice.model === model)) users.unshift("Modelo padrão");
  return users.length > 0 ? new Intl.ListFormat("pt-BR").format(users) : "Sem uso definido";
}

function RowError({ error }: { error: unknown }) {
  return (
    <div className="py-3">
      <ErrorNotice error={error} />
    </div>
  );
}
