import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { request } from "../../api/client";
import { useConnections } from "../../api/connections";
import { useAgents } from "../../api/conversations";
import { queryKeys } from "../../api/queryKeys";
import { useSettings } from "../../api/settings";
import { useDeleteWithWork } from "../../api/useDeleteWithWork";
import type { Agent } from "../../domain/agent";
import { buildAgentPath } from "../../routes";
import { EmptyState, ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { createBlankDraft, pickAgentFields } from "./agentDraft";
import { AgentForm } from "./AgentForm";

export function NewAgentPage() {
  const navigate = useNavigate();
  const settings = useSettings();
  const connections = useConnections();
  const error = settings.error ?? connections.error;
  if (error) return <LoadFailure error={error} />;
  if (!settings.data || !connections.data) return <Loading />;

  return (
    <AgentForm
      title="Novo agente"
      submitLabel="Criar agente"
      initial={createBlankDraft(settings.data.max_steps)}
      connections={connections.data}
      onSaved={(agent) => void navigate(buildAgentPath(agent.id))}
      onCancel={() => void navigate("/")}
    />
  );
}

export function EditAgentPage() {
  const { agentId = "" } = useParams();
  const { data: agents = [] } = useAgents();
  const agent = agents.find(({ id }) => id === agentId);
  if (!agent) return <EmptyState title="Agente não encontrado">Escolha um agente na lista ao lado.</EmptyState>;
  return <EditAgent key={agent.id} agent={agent} />;
}

function EditAgent({ agent }: { agent: Agent }) {
  const navigate = useNavigate();
  const soul = useIdentityText(agent.id, "soul");
  const memory = useIdentityText(agent.id, "memory");
  const connections = useConnections();
  const [isDeleting, setIsDeleting] = useState(false);
  const error = soul.error ?? memory.error ?? connections.error;
  if (error) return <LoadFailure error={error} />;
  if (soul.data === undefined || memory.data === undefined || !connections.data) return <Loading />;

  const goBack = () => void navigate(buildAgentPath(agent.id));
  return (
    <>
      <AgentForm
        title={`Editar ${agent.name}`}
        submitLabel="Salvar"
        agentId={agent.id}
        initial={{
          ...pickAgentFields(agent),
          instructions: soul.data,
          memory: memory.data,
          connectionIds: connections.data.filter(({ agent_ids }) => agent_ids.includes(agent.id)).map((connection) => connection.id),
        }}
        connections={connections.data}
        onSaved={goBack}
        onCancel={goBack}
        extraAction={
          <Button variant="secondary" className="text-danger" onClick={() => setIsDeleting(true)}>
            Apagar agente
          </Button>
        }
      />
      {isDeleting && <DeleteAgentDialog agent={agent} onClose={() => setIsDeleting(false)} />}
    </>
  );
}

function DeleteAgentDialog({ agent, onClose }: { agent: Agent; onClose: () => void }) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const { hasUnsavedWork, error, isWorking, confirm } = useDeleteWithWork(`/agents/${agent.id}`, async () => {
    // Sai da lista antes de navegar, senão a tela inicial poderia abrir o agente apagado.
    client.setQueryData<Agent[]>(queryKeys.agents, (agents) => agents?.filter(({ id }) => id !== agent.id));
    await navigate("/", { replace: true });
    const affected = [queryKeys.agents, queryKeys.threads, queryKeys.pendingApprovals, queryKeys.connections, queryKeys.schedules, queryKeys.activity];
    await Promise.all(affected.map((queryKey) => client.invalidateQueries({ queryKey })));
  });
  return (
    <ConfirmDialog
      title={`Apagar ${agent.name}?`}
      confirmLabel={hasUnsavedWork ? "Apagar e perder as mudanças" : "Apagar"}
      isWorking={isWorking}
      error={error}
      onConfirm={confirm}
      onClose={onClose}
    >
      {hasUnsavedWork
        ? "Este agente tem mudanças em arquivos que ainda não estão em um commit. Elas serão perdidas para sempre."
        : "As conversas, a memória e as tarefas agendadas deste agente serão apagadas para sempre."}
    </ConfirmDialog>
  );
}

/** Relido a cada abertura, porque o próprio agente muda a memória. */
function useIdentityText(agentId: string, file: "soul" | "memory") {
  return useQuery({
    queryKey: queryKeys[file](agentId),
    queryFn: async () => (await request<{ content: string }>("GET", `/agents/${agentId}/${file}`)).content,
    staleTime: Infinity,
    gcTime: 0,
  });
}

function Loading() {
  return <main className="flex-1 rounded-2xl bg-panel" aria-busy="true" />;
}

function LoadFailure({ error }: { error: unknown }) {
  return (
    <main className="flex-1 rounded-2xl bg-panel p-12">
      <ErrorNotice error={error} />
    </main>
  );
}
