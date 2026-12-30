import { Link } from "react-router";
import { usePendingApprovals, useThreads } from "../../api/conversations";
import { useAgentState } from "../../api/useAgentState";
import type { Agent } from "../../domain/agent";
import { describeHandoff, findHandoffSteps, type Handoff, type HandoffStep } from "../../domain/handoff";
import { buildThreadPath } from "../../routes";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import "./handoff.css";

const DOTS: Record<HandoffStep, string> = { done: "bg-success", current: "bg-news", ahead: "bg-line" };
const STEP_LABELS: Record<HandoffStep, string> = { done: "done", current: "in progress", ahead: "not yet" };

interface HandoffCardProps {
  handoff: Handoff;
  agents: Agent[];
  /** Aparece quando a outra conversa ou o colega já foram apagados. */
  fallback: string;
}

export function HandoffCard({ handoff, agents, fallback }: HandoffCardProps) {
  const thread = useThreads().data?.find(({ id }) => id === handoff.threadId);
  const isWaitingForUser = usePendingApprovals().data?.some(({ thread_id }) => thread_id === handoff.threadId) ?? false;
  const { state } = useAgentState(thread, isWaitingForUser);
  const author = agents.find(({ id }) => id === handoff.authorId);
  const colleague = agents.find(({ id }) => id === handoff.colleagueId);
  if (!thread || !colleague) return <p className="self-center text-center text-detail text-ink-muted wrap-anywhere">{fallback}</p>;

  const title = describeHandoff(handoff, colleague.name, thread, isWaitingForUser);
  const isRunning = handoff.status === "running";
  // Depois do fim, o colega pode estar em outro trabalho, que não é o deste cartão.
  const colleagueState = isRunning ? state : handoff.status === "failed" ? "error" : state === "done" ? "done" : "idle";
  return (
    <section aria-label={title} className="w-full max-w-[560px] self-center rounded-panel border border-line bg-card px-5 py-4">
      <div className="flex items-center gap-3.5">
        {author && (
          <>
            <AgentAvatar agent={author} size={48} state="idle" isCalm />
            <HandoffArrow status={handoff.status} isMoving={isRunning && thread.busy && !isWaitingForUser} />
          </>
        )}
        <AgentAvatar agent={colleague} size={48} state={colleagueState} isCalm />
        <div className="min-w-0 flex-1">
          <h2 className={`font-semibold wrap-anywhere ${isRunning && isWaitingForUser ? "text-attention" : ""}`}>{title}</h2>
          {!handoff.isFollowUp && <p className="mt-0.5 line-clamp-2 text-detail text-ink-muted wrap-anywhere">{thread.title}</p>}
        </div>
      </div>
      <div className="mt-4 flex flex-wrap items-center gap-x-5 gap-y-2 text-detail">
        <ol aria-label="Progress" className="flex flex-wrap gap-x-5 gap-y-2">
          {findHandoffSteps(handoff, thread).map(({ label, step }) => (
            <li key={label} className={`flex items-center gap-1.5 ${step === "ahead" ? "text-ink-muted" : ""}`}>
              <span aria-hidden="true" className={`size-2 rounded-full transition-colors duration-200 ${DOTS[step]}`} />
              {label}
              <span className="sr-only">, {STEP_LABELS[step]}</span>
            </li>
          ))}
        </ol>
        <Link to={buildThreadPath(thread.agent_id, thread.id)} className="ml-auto font-medium text-news hover:underline">
          Open conversation
        </Link>
      </div>
    </section>
  );
}

const ARROW_COLORS: Record<Handoff["status"], string> = { running: "text-news", finished: "text-success", failed: "text-danger" };

function HandoffArrow({ status, isMoving }: { status: Handoff["status"]; isMoving: boolean }) {
  return (
    <svg width="96" height="20" viewBox="0 0 96 20" aria-hidden="true" className={`shrink-0 max-sm:w-12 ${ARROW_COLORS[status]}`} fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
      <svg x="2" width="83" height="20" overflow="hidden">
        <path d="M-8 10H92" strokeDasharray="2 8" className={isMoving ? "handoff-dots" : undefined} />
      </svg>
      <path d="M82 4L90 10L82 16" />
    </svg>
  );
}
