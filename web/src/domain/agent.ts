export const AGENT_COLORS = ["lime", "violet", "blue", "teal", "pink", "red"] as const;
export const AGENT_ACCESSORIES = ["gradcap", "beret", "headphones", "glasses", "hardhat", "none"] as const;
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
  permissions: Record<PermissionAction, PermissionPolicy>;
}
