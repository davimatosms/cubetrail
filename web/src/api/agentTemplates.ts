import { useQuery } from "@tanstack/react-query";
import type { AgentAccessory, AgentColor } from "../domain/agent";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface AgentTemplate {
  id: string;
  name: string;
  role: string;
  color: AgentColor;
  accessory: AgentAccessory;
  instructions: string;
}

export function useAgentTemplates() {
  return useQuery({ queryKey: queryKeys.agentTemplates, queryFn: async () => (await request<{ templates: AgentTemplate[] }>("GET", "/agents/templates")).templates, staleTime: Infinity });
}
