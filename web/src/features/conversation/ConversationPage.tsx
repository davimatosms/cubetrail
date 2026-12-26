import { useParams } from "react-router";
import { useAgents, useThreads } from "../../api/conversations";
import { findThreadsOfAgent } from "../../domain/conversation";
import { EmptyState, ErrorNotice } from "../../shared/feedback/Notice";
import { ConversationView } from "./ConversationView";

export function ConversationPage({ isNew = false }: { isNew?: boolean }) {
  const { agentId = "", threadId } = useParams();
  const { data: agents = [] } = useAgents();
  const threads = useThreads();
  const agent = agents.find(({ id }) => id === agentId);

  if (!agent) return <EmptyState title="Agent not found">Choose an agent from the list on the side.</EmptyState>;
  if (threads.isPending) return <main className="flex-1 rounded-panel bg-panel" aria-busy="true" />;
  if (!threads.data) {
    return (
      <main className="flex-1 rounded-panel bg-panel p-12">
        <ErrorNotice error={threads.error} />
      </main>
    );
  }

  const agentThreads = findThreadsOfAgent(threads.data, agent.id);
  const requested = threadId ? agentThreads.find(({ id }) => id === threadId) : agentThreads[0];
  const thread = isNew ? undefined : requested;
  if (threadId && !thread) return <EmptyState title="Conversation not found">It may have been deleted.</EmptyState>;

  // A key reinicia o rascunho e o painel ao trocar de conversa.
  return <ConversationView key={`${agent.id}/${thread?.id ?? "nova"}`} agent={agent} agents={agents} thread={thread} agentThreads={agentThreads} />;
}
