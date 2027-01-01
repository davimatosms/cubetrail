import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate, useParams } from "react-router";
import { useAgentTemplates, type AgentTemplate } from "../../api/agentTemplates";
import { request } from "../../api/client";
import { buildAgentFileUrl } from "../../api/agentFiles";
import { useConnections } from "../../api/connections";
import { useAgents } from "../../api/conversations";
import { queryKeys } from "../../api/queryKeys";
import { useSettings } from "../../api/settings";
import { useSkills } from "../../api/skills";
import { useDeleteWithWork } from "../../api/useDeleteWithWork";
import type { Agent } from "../../domain/agent";
import { buildAgentPath } from "../../routes";
import { EmptyState, ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { createBlankDraft, pickAgentFields } from "./agentDraft";
import { AgentForm } from "./AgentForm";
import { CommunityGrid } from "./CommunityGrid";
import { ImportAgent } from "./ImportAgent";
import { ShareAgentDialog } from "./ShareAgentDialog";
import { TemplateGrid } from "./TemplateGrid";

export function NewAgentPage() {
  const navigate = useNavigate();
  const settings = useSettings();
  const connections = useConnections();
  const skills = useSkills();
  const templates = useAgentTemplates();
  const [template, setTemplate] = useState<AgentTemplate | null>();
  const [isCommunity, setIsCommunity] = useState(false);
  const error = settings.error ?? connections.error ?? skills.error ?? templates.error;
  if (error) return <LoadFailure error={error} />;
  if (!settings.data || !connections.data || !skills.data || !templates.data) return <Loading />;

  if (template === undefined) {
    return (
      <main className="min-w-0 flex-1 overflow-y-auto rounded-panel bg-panel px-12 py-9 max-lg:px-5">
        <h1 className="text-page font-semibold">New agent</h1>
        <p className="mt-2 mb-6 text-ink-muted">{isCommunity ? "Agents made by other people and reviewed before they appear here." : "Start from a template or from scratch."}</p>
        <div role="group" aria-label="Where to start" className="mb-7 flex gap-5 border-b border-line">
          {["Templates", "Community"].map((label) => {
            const isCurrent = isCommunity === (label === "Community");
            return (
              <button key={label} type="button" aria-pressed={isCurrent} onClick={() => setIsCommunity(label === "Community")} className={`-mb-px border-b-2 pb-2.5 font-medium ${isCurrent ? "border-ink text-ink" : "border-transparent text-ink-muted hover:text-ink"}`}>
                {label}
              </button>
            );
          })}
        </div>
        {isCommunity ? <CommunityGrid /> : <TemplateGrid templates={templates.data} onSelect={setTemplate} />}
      </main>
    );
  }
  return (
    <AgentForm
      title="New agent"
      submitLabel="Create agent"
      initial={createBlankDraft(settings.data.max_steps, skills.data.map(({ name }) => name))}
      template={template}
      connections={connections.data}
      skills={skills.data}
      onSaved={(agent) => void navigate(buildAgentPath(agent.id))}
      onCancel={() => setTemplate(undefined)}
      extraAction={<ImportAgent skills={skills.data} onImported={(agent) => void navigate(buildAgentPath(agent.id))} />}
    />
  );
}

export function EditAgentPage() {
  const { agentId = "" } = useParams();
  const { data: agents = [] } = useAgents();
  const agent = agents.find(({ id }) => id === agentId);
  if (!agent) return <EmptyState title="Agent not found">Choose an agent from the list on the side.</EmptyState>;
  return <EditAgent key={agent.id} agent={agent} />;
}

function EditAgent({ agent }: { agent: Agent }) {
  const navigate = useNavigate();
  const soul = useIdentityText(agent.id, "soul");
  const memory = useIdentityText(agent.id, "memory");
  const connections = useConnections();
  const skills = useSkills();
  const [isDeleting, setIsDeleting] = useState(false);
  const [isSharing, setIsSharing] = useState(false);
  const error = soul.error ?? memory.error ?? connections.error ?? skills.error;
  if (error) return <LoadFailure error={error} />;
  if (soul.data === undefined || memory.data === undefined || !connections.data || !skills.data) return <Loading />;

  const goBack = () => void navigate(buildAgentPath(agent.id));
  return (
    <>
      <AgentForm
        title={`Edit ${agent.name}`}
        submitLabel="Save"
        agentId={agent.id}
        initial={{
          ...pickAgentFields(agent),
          instructions: soul.data,
          memory: memory.data,
          connectionIds: connections.data.filter(({ agent_ids }) => agent_ids.includes(agent.id)).map((connection) => connection.id),
          skillNames: skills.data.filter(({ agent_ids }) => agent_ids.includes(agent.id)).map(({ name }) => name),
        }}
        connections={connections.data}
        skills={skills.data}
        onSaved={goBack}
        onCancel={goBack}
        extraAction={
          <>
            <Button variant="quietDanger" onClick={() => setIsDeleting(true)}>
              Delete agent
            </Button>
            <a
              href={buildAgentFileUrl(agent.id)}
              download
              title="Instructions and your skills. No memory, permissions or apps."
              className="flex h-10 shrink-0 items-center rounded-full bg-control px-5 font-semibold hover:bg-line"
            >
              Export to a file
            </a>
            <Button variant="secondary" onClick={() => setIsSharing(true)}>
              Share to community
            </Button>
          </>
        }
      />
      {isSharing && <ShareAgentDialog agent={{ ...agent, instructions: soul.data, skills: skills.data.filter(({ agent_ids }) => agent_ids.includes(agent.id)) }} onClose={() => setIsSharing(false)} />}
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
      title={`Delete ${agent.name}?`}
      confirmLabel={hasUnsavedWork ? "Delete and lose the changes" : "Delete"}
      isWorking={isWorking}
      error={error}
      onConfirm={confirm}
      onClose={onClose}
    >
      {hasUnsavedWork
        ? "This agent has file changes that are not in a commit yet. They will be lost forever."
        : "This agent's conversations, memory and scheduled tasks will be deleted forever."}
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
  return <main className="flex-1 rounded-panel bg-panel" aria-busy="true" />;
}

function LoadFailure({ error }: { error: unknown }) {
  return (
    <main className="flex-1 rounded-panel bg-panel p-12">
      <ErrorNotice error={error} />
    </main>
  );
}
