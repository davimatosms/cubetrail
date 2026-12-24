import type { Agent } from "../../domain/agent";

/** O que o formulário edita: o agente, o texto dos arquivos dele e os apps e skills liberados. */
export interface AgentDraft extends Omit<Agent, "id" | "slug"> {
  instructions: string;
  memory: string;
  connectionIds: string[];
  skillNames: string[];
}

/** Só os campos que o servidor aceita alterar: ele recusa os outros, como id e slug. */
export function pickAgentFields({ name, role, provider, model, workspace_mode, max_steps, color, accessory, permissions }: Omit<Agent, "id" | "slug">): Omit<Agent, "id" | "slug"> {
  return { name, role, provider, model, workspace_mode, max_steps, color, accessory, permissions };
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
    instructions: "",
    memory: "",
    connectionIds: [],
    skillNames,
  };
}
