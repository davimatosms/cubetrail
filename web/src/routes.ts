export const ROUTES = {
  agent: "/agents/:agentId",
  thread: "/agents/:agentId/conversations/:threadId",
  newThread: "/agents/:agentId/new-conversation",
  editAgent: "/agents/:agentId/edit",
  newAgent: "/new-agent",
  schedules: "/scheduled",
  library: "/library",
  plugins: "/plugins",
  skills: "/plugins/skills",
  activity: "/activity",
  actionLog: "/activity/log",
  settings: "/settings",
  onboarding: "/welcome",
  pair: "/pair",
  /** A segunda janela do app do Mac, em volta da câmera. */
  island: "/island",
  /** A terceira, que o atalho abre por cima de qualquer app. */
  ask: "/ask",
} as const;

export function buildAgentPath(agentId: string): string {
  return `/agents/${encodeURIComponent(agentId)}`;
}

export function buildThreadPath(agentId: string, threadId: string): string {
  return `${buildAgentPath(agentId)}/conversations/${encodeURIComponent(threadId)}`;
}

export function buildMessagePath(agentId: string, threadId: string, position: number): string {
  return `${buildThreadPath(agentId, threadId)}?message=${position}`;
}

export function buildNewThreadPath(agentId: string): string {
  return `${buildAgentPath(agentId)}/new-conversation`;
}

export function buildEditAgentPath(agentId: string): string {
  return `${buildAgentPath(agentId)}/edit`;
}
