import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Mascot } from "../../shared/mascot/Mascot";

const STATUS: Record<Exclude<AgentState, "idle">, string> = {
  waiting: "Waiting for your answer",
  error: "Had a problem",
  working: "Working…",
  thinking: "Thinking…",
  done: "Just finished",
};

export function ConversationHeader({ agent, state }: { agent: Agent; state: AgentState }) {
  return (
    <header className="flex flex-col items-center px-4 pb-3 text-center">
      <Mascot agent={agent} size={76} state={state} />
      <h1 className="mt-2 text-[15px] font-semibold">{agent.name}</h1>
      <p role="status" className={`text-[13px] ${state === "waiting" ? "font-medium text-attention" : "text-ink-muted"}`}>
        {state === "idle" ? agent.role : STATUS[state]}
      </p>
    </header>
  );
}
