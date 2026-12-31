export type RuleEffect = "allow" | "deny";

export interface PermissionRule {
  id: string;
  /** Vazio quando vale para todos os projetos. */
  project_id: string;
  /** Vazio quando vale para todos os agentes. */
  agent_id: string;
  /** Vazio quando a regra é de comando. */
  app: string;
  /** Vazio para comando ou ação de app. */
  kind: "" | "site" | "search";
  pattern: string;
  effect: RuleEffect;
  created_at: string;
}

export function describeRule(rule: PermissionRule, agentName: string | undefined, projectName?: string): string {
  const verb = rule.kind === "site" ? "read this site" : rule.kind === "search" ? "search the web" : rule.app ? `use in ${rule.app}` : "run";
  if (rule.effect === "allow") return `${agentName ?? "Every agent"} can ${verb} without asking${projectName ? `, in ${projectName}` : ""}`;
  return agentName ? `${agentName} can never ${verb}` : `No agent can ${verb}`;
}
