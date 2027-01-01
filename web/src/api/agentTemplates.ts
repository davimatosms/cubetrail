import { useQuery } from "@tanstack/react-query";
import type { AgentAccessory, AgentColor } from "../domain/agent";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface AgentTemplate {
  id: string;
  name: string;
  role: string;
  /** Título sob o qual o modelo aparece, como "Development". */
  group: string;
  color: AgentColor;
  accessory: AgentAccessory;
  instructions: string;
}

/** Junta os modelos por grupo, na ordem em que os grupos aparecem. */
export function groupTemplates(templates: AgentTemplate[]): [string, AgentTemplate[]][] {
  const groups = new Map<string, AgentTemplate[]>();
  for (const template of templates) groups.set(template.group, [...(groups.get(template.group) ?? []), template]);
  return [...groups];
}

export function useAgentTemplates() {
  return useQuery({ queryKey: queryKeys.agentTemplates, queryFn: async () => (await request<{ templates: AgentTemplate[] }>("GET", "/agents/templates")).templates, staleTime: Infinity });
}
