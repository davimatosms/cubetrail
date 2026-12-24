export type RuleEffect = "allow" | "deny";

export interface PermissionRule {
  id: string;
  /** Vazio quando vale para todos os agentes. */
  agent_id: string;
  /** Vazio quando a regra é de comando. */
  app: string;
  pattern: string;
  effect: RuleEffect;
  created_at: string;
}

export function describeRule(rule: PermissionRule, agentName: string | undefined): string {
  const verb = rule.app ? `use in ${rule.app}` : "run";
  if (rule.effect === "allow") return `${agentName ?? "Every agent"} can ${verb} without asking`;
  return agentName ? `${agentName} can never ${verb}` : `No agent can ${verb}`;
}
