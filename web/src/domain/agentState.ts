/** Do mais urgente ao mais calmo. Quando dois valem, vence o primeiro. */
export type AgentState = "waiting" | "error" | "working" | "thinking" | "done" | "idle";

export const STATE_DESCRIPTIONS: Record<AgentState, string> = {
  waiting: "Needs you",
  error: "Had a problem",
  working: "Working…",
  thinking: "Thinking…",
  done: "Just finished",
  idle: "Resting",
};

export interface AgentSignals {
  isWaitingForUser: boolean;
  isBusy: boolean;
  /** Espera o modelo: nenhuma ferramenta em uso e nenhum texto chegando. */
  isThinking: boolean;
  hasFailed: boolean;
  hasJustFinished: boolean;
}

export function findAgentState({ isWaitingForUser, isBusy, isThinking, hasFailed, hasJustFinished }: AgentSignals): AgentState {
  if (isWaitingForUser) return "waiting";
  // Quem voltou a trabalhar já deixou o erro anterior para trás.
  if (isBusy) return isThinking ? "thinking" : "working";
  if (hasFailed) return "error";
  return hasJustFinished ? "done" : "idle";
}
