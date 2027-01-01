import { useQuery } from "@tanstack/react-query";
import type { AgentAccessory, AgentColor } from "../domain/agent";
import type { AgentFile } from "../domain/agentFile";
import { request } from "./client";

/** Um agente publicado por outra pessoa e aprovado pelo projeto. */
export interface CommunityAgent extends AgentFile {
  id: string;
  /** Usuário do GitHub de quem publicou. */
  author: string;
  color: AgentColor;
  accessory: AgentAccessory;
}

export function useCommunityAgents() {
  return useQuery({ queryKey: ["community-agents"], queryFn: async () => (await request<{ agents: CommunityAgent[] }>("GET", "/community/agents")).agents });
}
