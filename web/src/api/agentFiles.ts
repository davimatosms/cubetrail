import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Agent } from "../domain/agent";
import type { AgentFile } from "../domain/agentFile";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function buildAgentFileUrl(agentId: string): string {
  return `/api/agents/${encodeURIComponent(agentId)}/export`;
}

export function useImportAgent() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (file: AgentFile) => request<Agent>("POST", "/agents/import", file),
    onSuccess: () => Promise.all([queryKeys.agents, queryKeys.skills].map((queryKey) => client.invalidateQueries({ queryKey }))),
  });
}
