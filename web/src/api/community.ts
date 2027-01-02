import { useQuery } from "@tanstack/react-query";
import type { AgentAccessory, AgentColor } from "../domain/agent";
import type { Look } from "../domain/look";
import type { AgentFile } from "../domain/agentFile";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface SharedAgent extends AgentFile {
  color: AgentColor;
  accessory: AgentAccessory;
  look?: Look;
}

/** Um agente publicado por outra pessoa e aprovado pelo projeto. */
export interface CommunityAgent extends SharedAgent {
  id: string;
  /** Usuário do GitHub de quem publicou. */
  author: string;
}

/** O que seria publicado. Quem envia é a pessoa, no GitHub. */
export interface SharePreview {
  agent: SharedAgent;
  has_secret: boolean;
  /** `text` só vem quando o agente não cabe no endereço e precisa ser colado. */
  submission: { url: string; text?: string };
}

export function useCommunityAgents() {
  return useQuery({ queryKey: queryKeys.communityAgents, queryFn: async () => (await request<{ agents: CommunityAgent[] }>("GET", "/community/agents")).agents, staleTime: 5 * 60_000, retry: false });
}

export function useSharePreview(agentId: string) {
  return useQuery({ queryKey: queryKeys.sharePreview(agentId), queryFn: () => request<SharePreview>("GET", `/agents/${encodeURIComponent(agentId)}/share`), gcTime: 0, retry: false });
}
