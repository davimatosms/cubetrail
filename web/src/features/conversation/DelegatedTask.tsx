import type { ReactNode } from "react";
import { Link } from "react-router";
import { useThreads } from "../../api/conversations";
import type { Agent } from "../../domain/agent";
import { buildThreadPath } from "../../routes";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { MarkdownText } from "./MarkdownText";

interface DelegatedTaskProps {
  /** Ausente quando o agente que pediu já foi apagado. */
  author: Agent | undefined;
  text: string;
  originThreadId: string;
  isAnswer: boolean;
}

export function DelegatedTask({ author, text, originThreadId, isAnswer }: DelegatedTaskProps) {
  const name = author?.name ?? "another agent";
  return (
    <>
      <p className="self-center text-center text-detail text-ink-muted">
        {isAnswer ? `${name} answered` : `New task from ${name}`}
        <ThreadLink threadId={originThreadId}>See where it came from</ThreadLink>
      </p>
      <div className="flex max-w-[min(85%,36rem)] items-start gap-3 self-end">
        <div className="flex min-w-0 flex-col items-end">
          <p className="mb-1 text-label text-ink-muted">{name}</p>
          <div className="max-w-full rounded-panel border border-[#4a3be0] bg-[#4a3be0]/25 px-4 py-2.5 leading-reading">
            <MarkdownText text={text} />
          </div>
        </div>
        {author && <AgentAvatar agent={author} size={36} />}
      </div>
    </>
  );
}

/** Some quando a outra conversa já foi apagada. */
export function ThreadLink({ threadId, children }: { threadId: string; children: ReactNode }) {
  const thread = useThreads().data?.find(({ id }) => id === threadId);
  if (!thread) return null;
  return (
    <>
      {" · "}
      <Link to={buildThreadPath(thread.agent_id, thread.id)} className="font-medium text-news hover:underline">
        {children}
      </Link>
    </>
  );
}
