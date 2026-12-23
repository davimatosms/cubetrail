import { useState } from "react";
import { useDisconnectApp, useRefreshConnection, useSetConnectionAgents, useStartAppLogin } from "../../api/connections";
import { useAgents } from "../../api/conversations";
import type { Connection } from "../../domain/connection";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Mascot } from "../../shared/mascot/Mascot";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Dialog } from "../../shared/ui/Dialog";
import { Switch } from "../../shared/ui/Switch";

interface ManageConnectionDialogProps {
  connection: Connection;
  onDisconnected: (revoked: boolean) => void;
  onClose: () => void;
}

export function ManageConnectionDialog({ connection, onDisconnected, onClose }: ManageConnectionDialogProps) {
  const { id, name, url, tools, agent_ids, trusts_read_only } = connection;
  const { data: agents = [] } = useAgents();
  const setAgents = useSetConnectionAgents(id);
  const refresh = useRefreshConnection(id);
  const login = useStartAppLogin();
  const disconnect = useDisconnectApp(id);
  const [isLeaving, setIsLeaving] = useState(false);
  const error = setAgents.error ?? refresh.error ?? login.error;

  if (isLeaving) {
    return (
      <ConfirmDialog
        title={`Desconectar ${name}?`}
        confirmLabel="Desconectar"
        isWorking={disconnect.isPending}
        error={disconnect.error}
        onConfirm={() => disconnect.mutate(undefined, { onSuccess: ({ revoked }) => onDisconnected(revoked) })}
        onClose={() => setIsLeaving(false)}
      >
        Os agentes param de usar este app, e o acesso guardado é apagado do cofre do sistema.
      </ConfirmDialog>
    );
  }

  return (
    <Dialog title={name} onClose={onClose}>
      <p className="font-mono text-[13px] wrap-anywhere text-ink-muted">{url}</p>
      <section aria-label="Quem pode usar">
        <h3 className="font-medium">Quem pode usar</h3>
        <ul className="mt-2 divide-y divide-line rounded-2xl border border-line bg-card px-4">
          {agents.map((agent) => (
            <li key={agent.id} className="flex items-center gap-3 py-2.5">
              <Mascot agent={agent} size={28} />
              <span className="min-w-0 flex-1 truncate">{agent.name}</span>
              <Switch
                label={agent.name}
                isOn={agent_ids.includes(agent.id)}
                disabled={setAgents.isPending}
                onChange={(isOn) => setAgents.mutate(isOn ? [...agent_ids, agent.id] : agent_ids.filter((other) => other !== agent.id))}
              />
            </li>
          ))}
        </ul>
      </section>
      <details>
        <summary className="cursor-pointer rounded-md font-medium">
          {tools.length} {tools.length === 1 ? "ferramenta" : "ferramentas"}
        </summary>
        <ul className="mt-2 flex max-h-56 flex-col gap-2 overflow-y-auto">
          {tools.map((tool) => (
            <li key={tool.name} className="text-[13px]">
              <span className="font-mono wrap-anywhere">{tool.name}</span>
              <span className="text-ink-muted">{tool.read_only && trusts_read_only ? " · sem aprovação" : " · pede aprovação"}</span>
              {tool.description && <span className="line-clamp-2 text-ink-muted">{tool.description}</span>}
            </li>
          ))}
        </ul>
      </details>
      {error && <ErrorNotice error={error} />}
      <div className="flex flex-wrap gap-3">
        <Button variant="secondary" disabled={refresh.isPending} onClick={() => refresh.mutate(undefined)}>
          {refresh.isPending ? "Atualizando" : "Atualizar ferramentas"}
        </Button>
        <Button variant="secondary" disabled={login.isPending} onClick={() => login.mutate({ connectionId: id, client_id: "", client_secret: "" }, { onSuccess: onClose })}>
          Entrar de novo
        </Button>
        <Button variant="quietDanger" onClick={() => setIsLeaving(true)}>
          Desconectar
        </Button>
      </div>
    </Dialog>
  );
}
