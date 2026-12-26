import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { WORK_DESCRIPTIONS, type WorkKind } from "../../domain/toolActivity";
import { Mascot } from "../../shared/mascot/Mascot";
import { WorkBadge } from "../../shared/mascot/WorkBadge";

const STATUS: Record<Exclude<AgentState, "idle">, string> = {
  waiting: "Waiting for your answer",
  error: "Had a problem",
  working: "Working…",
  thinking: "Thinking…",
  done: "Just finished",
};

export function ConversationHeader({ agent, state, work }: { agent: Agent; state: AgentState; work?: WorkKind }) {
  return (
    <header className="flex flex-col items-center px-4 pb-3 text-center">
      <div className="relative">
        <Mascot agent={agent} size={96} state={state} />
        {work && (
          <span className="absolute -right-3 -bottom-2">
            <WorkBadge key={work} kind={work} size={38} />
          </span>
        )}
      </div>
      <h1 className="mt-2 text-[15px] font-semibold">{agent.name}</h1>
      <p role="status" className={`text-[13px] ${state === "waiting" ? "font-medium text-attention" : "text-ink-muted"}`}>
        {work ? WORK_DESCRIPTIONS[work] : state === "idle" ? agent.role : STATUS[state]}
      </p>
    </header>
  );
}
