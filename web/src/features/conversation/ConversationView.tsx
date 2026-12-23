import { useMemo } from "react";
import { useDraft, useMessages, useThreadApprovals } from "../../api/conversations";
import { useLive } from "../../api/liveContext";
import { useSendMessage } from "../../api/useSendMessage";
import type { Agent } from "../../domain/agent";
import type { Thread } from "../../domain/conversation";
import { buildTimeline } from "../../domain/timeline";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { ConversationHeader } from "./ConversationHeader";
import { MessageComposer } from "./MessageComposer";
import { Timeline } from "./Timeline";
import { TimelineEntry } from "./TimelineEntry";

interface ConversationViewProps {
  agent: Agent;
  agents: Agent[];
  thread: Thread | undefined;
}

export function ConversationView({ agent, agents, thread }: ConversationViewProps) {
  const { sendCommand } = useLive();
  const { sendMessage, error } = useSendMessage(agent.id, thread);

  return (
    <main className="flex min-w-0 flex-1 flex-col rounded-2xl bg-panel">
      {thread ? <ThreadTimeline agent={agent} agents={agents} thread={thread} /> : <NewConversation agent={agent} />}
      {error !== null && (
        <div className="px-4 pt-2">
          <ErrorNotice error={error} />
        </div>
      )}
      <MessageComposer
        agentName={agent.name}
        isBusy={thread?.busy ?? false}
        onSend={sendMessage}
        onStop={() => thread && sendCommand({ type: "thread.stop", thread_id: thread.id, payload: {} })}
      />
    </main>
  );
}

function NewConversation({ agent }: { agent: Agent }) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center">
      <ConversationHeader agent={agent} isWaitingForUser={false} isBusy={false} />
      <p className="px-4 text-center text-ink-muted">O que vamos fazer?</p>
    </div>
  );
}

function ThreadTimeline({ agent, agents, thread }: { agent: Agent; agents: Agent[]; thread: Thread }) {
  const messages = useMessages(thread.id);
  const { data: approvals = [] } = useThreadApprovals(thread.id);
  const draft = useDraft(thread.id);
  const items = useMemo(
    () => buildTimeline({ messages: messages.data?.pages.toReversed().flatMap((page) => page.messages) ?? [], approvals, draft, isBusy: thread.busy }),
    [messages.data, approvals, draft, thread.busy],
  );

  return (
    <>
      <ConversationHeader agent={agent} isWaitingForUser={approvals.some(({ status }) => status === "pending")} isBusy={thread.busy} />
      {messages.error && (
        <div className="px-4">
          <ErrorNotice error={messages.error} />
        </div>
      )}
      <Timeline
        label={`Conversa com ${agent.name}`}
        items={items}
        renderItem={(item) => <TimelineEntry item={item} owner={agent} agents={agents} />}
        hasOlder={messages.hasNextPage}
        isLoadingOlder={messages.isFetchingNextPage}
        onLoadOlder={() => void messages.fetchNextPage()}
      />
    </>
  );
}
