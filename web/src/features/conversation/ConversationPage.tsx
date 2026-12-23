import { useParams } from "react-router";
import { findAgent, findConversation } from "../../domain/workspace";
import { useWorkspace } from "../../state/workspaceContext";
import { ConversationView } from "./ConversationView";

export function ConversationPage() {
  const { agentId = "" } = useParams();
  const { workspace } = useWorkspace();
  const agent = findAgent(workspace, agentId);
  const conversation = findConversation(workspace, agentId);

  if (!agent || !conversation) {
    return (
      <main className="flex-1 rounded-2xl bg-panel p-12">
        <h1 className="text-[26px] font-semibold">Agente não encontrado</h1>
        <p className="mt-2 text-ink-muted">Escolha um agente na lista ao lado.</p>
      </main>
    );
  }

  // A key reinicia o rascunho e o painel ao trocar de agente.
  return <ConversationView key={agent.id} agent={agent} conversation={conversation} />;
}
