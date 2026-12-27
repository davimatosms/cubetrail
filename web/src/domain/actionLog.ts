export type ActionDecision = "automatic" | "permission" | "full_access" | "rule" | "user" | "reviewer" | "hook" | "mode" | "expired";
export type ActionOutcome = "done" | "failed" | "interrupted" | "not_run";

/** Uma linha do registro. Não traz os dados enviados nem o resultado. */
export interface ActionRecord {
  position: number;
  at: string;
  agent_id: string;
  /** Como o agente se chamava na hora. */
  agent_name: string;
  thread_id: string;
  /** Vazio quando a conversa foi apagada. */
  owner_id: string;
  tool: string;
  title: string;
  /** O comando ou o site. */
  target: string;
  decision: ActionDecision;
  rule: string;
  outcome: ActionOutcome;
}

export const OUTCOME_LABELS: Record<ActionOutcome, string> = { done: "Done", failed: "Failed", interrupted: "Interrupted", not_run: "Did not run" };

export function describeDecision({ decision, rule, outcome }: Pick<ActionRecord, "decision" | "rule" | "outcome">): string {
  const wasRefused = outcome === "not_run";
  switch (decision) {
    case "automatic":
      return "Never needs approval";
    case "permission":
      return "Allowed by the agent's permissions";
    case "full_access":
      return "Allowed by full access";
    case "rule":
      return `${wasRefused ? "Blocked" : "Allowed"} by the rule “${rule}”`;
    case "user":
      return wasRefused ? "You rejected" : "You approved";
    case "reviewer":
      return "Found safe by the automatic reviewer";
    case "hook":
      return `Blocked by the hook “${rule}”`;
    case "mode":
      return "Blocked: the agent could only read";
    case "expired":
      return "Nobody answered";
  }
}
