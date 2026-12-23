import { useState } from "react";
import type { Agent } from "../../domain/agent";
import { findLatestApproval, findPendingApproval, type Conversation } from "../../domain/conversation";
import { useWorkspace } from "../../state/workspaceContext";
import { ConversationHeader } from "./ConversationHeader";
import { FileChangePanel } from "./FileChangePanel";
import { MessageComposer } from "./MessageComposer";
import { Timeline } from "./Timeline";

/** Abaixo desta largura (breakpoint lg), a mudança de código cobre a conversa. */
const SIDE_BY_SIDE_MIN_WIDTH = 1024;

interface ConversationViewProps {
  agent: Agent;
  conversation: Conversation;
}

export function ConversationView({ agent, conversation }: ConversationViewProps) {
  const { sendMessage, decideApproval } = useWorkspace();
  const isWaitingForUser = findPendingApproval(conversation) !== undefined;
  const [isFileChangeOpen, setIsFileChangeOpen] = useState(isWaitingForUser && window.innerWidth >= SIDE_BY_SIDE_MIN_WIDTH);
  const fileChange = findLatestApproval(conversation)?.fileChange;

  return (
    <div className="relative flex min-w-0 flex-1 gap-3">
      <main className="flex min-w-0 flex-1 flex-col rounded-2xl bg-panel">
        <ConversationHeader agent={agent} isWaitingForUser={isWaitingForUser} />
        <Timeline
          agent={agent}
          items={conversation.timeline}
          onDecideApproval={(approvalId, decision) => decideApproval(agent.id, approvalId, decision)}
          onOpenFileChange={() => setIsFileChangeOpen(true)}
        />
        <MessageComposer agentName={agent.name} onSend={(text) => sendMessage(agent.id, text)} />
      </main>
      {fileChange && isFileChangeOpen && <FileChangePanel change={fileChange} onClose={() => setIsFileChangeOpen(false)} />}
    </div>
  );
}
