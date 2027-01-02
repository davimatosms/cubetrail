import type { Look } from "./look";

export const AGENT_COLORS = ["lime", "violet", "blue", "teal", "pink", "red", "ice", "classic", "orange", "gold", "mint", "blush"] as const;
export const AGENT_ACCESSORIES = ["gradcap", "beret", "headphones", "glasses", "hardhat", "bowtie", "megaphone", "visor", "none"] as const;
export type AgentColor = (typeof AGENT_COLORS)[number];
export type AgentAccessory = (typeof AGENT_ACCESSORIES)[number];

export type PermissionAction = "read_files" | "write_files" | "run_commands";
export type PermissionPolicy = "allow" | "ask";
export type WorkspaceMode = "none" | "shared" | "worktree";

export interface Agent {
  id: string;
  slug: string;
  name: string;
  role: string;
  /** Vazio usa o modelo padrão das configurações. */
  provider: string;
  model: string;
  workspace_mode: WorkspaceMode;
  max_steps: number;
  color: AgentColor;
  accessory: AgentAccessory;
  /** Sem peças escolhidas, vale o acessório. */
  look?: Look | null;
  permissions: Record<PermissionAction, PermissionPolicy>;
  /** Trabalha sem perguntar, menos no que sempre pergunta. Só a pessoa liga. */
  full_access: boolean;
  pinned: boolean;
  /** Sai da lista principal, mas continua trabalhando. */
  hidden: boolean;
  /** O que o agente disse depois disto é novo para a pessoa. */
  seen_at: string;
}

/** O que basta para desenhar o pinguim de um agente. */
export type Appearance = Pick<Agent, "color" | "accessory" | "look">;

/** Fixados primeiro e ocultos por último. O resto mantém a ordem. */
export function sortTeam(agents: Agent[]): Agent[] {
  const rank = ({ pinned, hidden }: Agent) => (hidden ? 2 : pinned ? 0 : 1);
  return agents.toSorted((one, other) => rank(one) - rank(other));
}
