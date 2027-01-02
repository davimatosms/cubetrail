import type { AgentTemplate } from "../../api/agentTemplates";
import type { Agent } from "../../domain/agent";

/** A lista da lateral cuida do resto. */
type AgentFields = Omit<Agent, "id" | "slug" | "pinned" | "hidden" | "seen_at">;

/** O que o formulário edita: o agente, o texto dos arquivos dele e os apps e skills liberados. */
export interface AgentDraft extends AgentFields {
  instructions: string;
  memory: string;
  connectionIds: string[];
  skillNames: string[];
}

/** Só os campos que o servidor aceita alterar: ele recusa os outros, como id e slug. */
export function pickAgentFields({ name, role, provider, model, workspace_mode, max_steps, color, accessory, look, permissions, full_access }: AgentFields): AgentFields {
  return { name, role, provider, model, workspace_mode, max_steps, color, accessory, look, permissions, full_access };
}

export function createBlankDraft(maxSteps: number, skillNames: string[]): AgentDraft {
  return {
    name: "",
    role: "",
    provider: "",
    model: "",
    workspace_mode: "shared",
    max_steps: maxSteps,
    color: "lime",
    accessory: "gradcap",
    permissions: { read_files: "allow", write_files: "ask", run_commands: "ask" },
    full_access: false,
    instructions: "",
    memory: "",
    connectionIds: [],
    skillNames,
  };
}

/** Sem modelo, o rascunho continua em branco. */
export function applyTemplate(draft: AgentDraft, template: AgentTemplate | null): AgentDraft {
  if (!template) return draft;
  const { name, role, color, accessory, instructions } = template;
  return { ...draft, name, role, color, accessory, look: undefined, instructions };
}
