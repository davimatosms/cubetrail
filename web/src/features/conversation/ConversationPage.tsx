import { useEffect, useRef } from "react";
import { useParams } from "react-router";
import { useAgents, useThreads } from "../../api/conversations";
import { useProjects, useSelectProject } from "../../api/projects";
import { findThreadsOfAgent } from "../../domain/conversation";
import { EmptyState, ErrorNotice } from "../../shared/feedback/Notice";
import { ConversationView } from "./ConversationView";

export function ConversationPage({ isNew = false }: { isNew?: boolean }) {
  const { agentId = "", threadId } = useParams();
  const { data: agents = [] } = useAgents();
  const threads = useThreads();
  const projects = useProjects();
  const { mutate: selectProject } = useSelectProject();
  const agent = agents.find(({ id }) => id === agentId);

  const opened = threads.data?.find(({ id }) => id === threadId);
  const current = projects.data?.find((project) => project.current);
  const openedProject = projects.data?.find(({ id }) => id === opened?.project_id);

  // Uma conversa aberta por um aviso, pela busca ou pela ilha traz o projeto dela, uma vez só.
  const followedRef = useRef<string>(undefined);
  useEffect(() => {
    if (!opened || !openedProject || followedRef.current === opened.id) return;
    followedRef.current = opened.id;
    if (!openedProject.current) selectProject(openedProject.id);
  }, [opened, openedProject, selectProject]);

  if (!agent) return <EmptyState title="Agent not found">Choose an agent from the list on the side.</EmptyState>;
  if (threads.isPending || projects.isPending) return <main className="flex-1 rounded-panel bg-panel" aria-busy="true" />;
  if (!threads.data) {
    return (
      <main className="flex-1 rounded-panel bg-panel p-12">
        <ErrorNotice error={threads.error} />
      </main>
    );
  }

  const project = openedProject ?? current;
  const agentThreads = findThreadsOfAgent(threads.data, agent.id, project?.id);
  const requested = threadId ? agentThreads.find(({ id }) => id === threadId) : agentThreads[0];
  const thread = isNew ? undefined : requested;
  if (threadId && !thread) return <EmptyState title="Conversation not found">It may have been deleted.</EmptyState>;

  // A key reinicia o rascunho e o painel ao trocar de conversa.
  return <ConversationView key={`${agent.id}/${thread?.id ?? `nova/${project?.id}`}`} project={project} agent={agent} agents={agents} thread={thread} agentThreads={agentThreads} />;
}
