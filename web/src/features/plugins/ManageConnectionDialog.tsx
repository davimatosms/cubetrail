import { useState } from "react";
import { useAppCatalog, useDisconnectApp, useRefreshConnection, useSetConnectionAgents, useSetConnectionTrust, useStartAppLogin } from "../../api/connections";
import { useAgents } from "../../api/conversations";
import type { Connection } from "../../domain/connection";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button, BUTTON_LINK } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Dialog } from "../../shared/ui/Dialog";
import { Switch } from "../../shared/ui/Switch";

interface ManageConnectionDialogProps {
  connection: Connection;
  onDisconnected: (revoked: boolean) => void;
  onClose: () => void;
}

export function ManageConnectionDialog({ connection, onDisconnected, onClose }: ManageConnectionDialogProps) {
  const { id, name, url, command, tools, agent_ids, trusts_read_only } = connection;
  const { data: agents = [] } = useAgents();
  const setAgents = useSetConnectionAgents(id);
  const setTrust = useSetConnectionTrust(id);
  const contentUrl = useAppCatalog().data?.find((app) => app.url === url)?.content_url;
  const refresh = useRefreshConnection(id);
  const login = useStartAppLogin();
  const disconnect = useDisconnectApp(id);
  const [isLeaving, setIsLeaving] = useState(false);
  const error = setAgents.error ?? setTrust.error ?? refresh.error ?? login.error;

  if (isLeaving) {
    return (
      <ConfirmDialog
        title={`Disconnect ${name}?`}
        confirmLabel="Disconnect"
        isWorking={disconnect.isPending}
        error={disconnect.error}
        onConfirm={() => disconnect.mutate(undefined, { onSuccess: ({ revoked }) => onDisconnected(revoked) })}
        onClose={() => setIsLeaving(false)}
      >
        Agents stop using this app, and its saved access is deleted from the system vault.
      </ConfirmDialog>
    );
  }

  return (
    <Dialog title={name} onClose={onClose}>
      <p className="font-mono text-detail wrap-anywhere text-ink-muted">{command || url}</p>
      {contentUrl && (
        <div className="flex flex-wrap items-center gap-3 rounded-card border border-line bg-card p-4">
          <p className="min-w-0 flex-1 text-ink-muted">{name} only opens the repositories you choose there.</p>
          <a href={contentUrl} target="_blank" rel="noreferrer" className={BUTTON_LINK}>
            Choose repositories
          </a>
        </div>
      )}
      <section aria-label="Who can use it">
        <h3 className="font-medium">Who can use it</h3>
        <ul className="mt-2 divide-y divide-line rounded-card border border-line bg-card px-4">
          {agents.map((agent) => (
            <li key={agent.id} className="flex items-center gap-3 py-2.5">
              <AgentAvatar agent={agent} size={28} />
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
      <div className="flex items-center gap-3">
        <div className="min-w-0 flex-1">
          <p className="font-medium">Read without asking for approval</p>
          <p className="text-detail text-ink-muted">Only for what the app declares as read-only. Any change still asks.</p>
        </div>
        <Switch label="Read without asking for approval" isOn={trusts_read_only} disabled={setTrust.isPending} onChange={(isOn) => setTrust.mutate(isOn)} />
      </div>
      <details>
        <summary className="cursor-pointer rounded-small font-medium">
          {tools.length} {tools.length === 1 ? "tool" : "tools"}
        </summary>
        <ul className="mt-2 flex max-h-56 flex-col gap-2 overflow-y-auto">
          {tools.map((tool) => (
            <li key={tool.name} className="text-detail">
              <span className="font-mono wrap-anywhere">{tool.name}</span>
              <span className="text-ink-muted">{tool.read_only && trusts_read_only ? " · no approval" : " · asks for approval"}</span>
              {tool.description && <span className="line-clamp-2 text-ink-muted">{tool.description}</span>}
            </li>
          ))}
        </ul>
      </details>
      {error && <ErrorNotice error={error} />}
      <div className="flex flex-wrap gap-3">
        <Button variant="secondary" disabled={refresh.isPending} onClick={() => refresh.mutate(undefined)}>
          {refresh.isPending ? "Refreshing" : "Refresh tools"}
        </Button>
        {!command && (
          <Button variant="secondary" disabled={login.isPending} onClick={() => login.mutate({ connectionId: id, client_id: "", client_secret: "" }, { onSuccess: onClose })}>
            Sign in again
          </Button>
        )}
        <Button variant="quietDanger" onClick={() => setIsLeaving(true)}>
          Disconnect
        </Button>
      </div>
    </Dialog>
  );
}
