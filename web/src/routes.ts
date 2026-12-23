export const ROUTES = {
  conversation: "/agentes/:agentId",
  newAgent: "/agentes/novo",
  schedules: "/agendadas",
  plugins: "/plugins",
  activity: "/atividade",
  settings: "/configuracoes",
} as const;

export function buildConversationPath(agentId: string): string {
  return `/agentes/${encodeURIComponent(agentId)}`;
}
