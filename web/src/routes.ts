export const ROUTES = {
  agent: "/agentes/:agentId",
  thread: "/agentes/:agentId/conversas/:threadId",
  newThread: "/agentes/:agentId/nova-conversa",
  editAgent: "/agentes/:agentId/editar",
  newAgent: "/novo-agente",
  schedules: "/agendadas",
  plugins: "/plugins",
  activity: "/atividade",
  settings: "/configuracoes",
  onboarding: "/primeiro-uso",
} as const;

export function buildAgentPath(agentId: string): string {
  return `/agentes/${encodeURIComponent(agentId)}`;
}

export function buildThreadPath(agentId: string, threadId: string): string {
  return `${buildAgentPath(agentId)}/conversas/${encodeURIComponent(threadId)}`;
}

export function buildNewThreadPath(agentId: string): string {
  return `${buildAgentPath(agentId)}/nova-conversa`;
}

export function buildEditAgentPath(agentId: string): string {
  return `${buildAgentPath(agentId)}/editar`;
}
