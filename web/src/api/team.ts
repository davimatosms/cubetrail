import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Agent } from "../domain/agent";
import type { ModelChoice } from "../domain/models";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export interface ListingChange {
  agentId: string;
  pinned?: boolean;
  hidden?: boolean;
  unread?: boolean;
}

export function useArrangeAgent() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ agentId, ...change }: ListingChange) => request<Agent>("PATCH", `/agents/${encodeURIComponent(agentId)}/listing`, change),
    onSuccess: (changed) => client.setQueryData<Agent[]>(queryKeys.agents, (agents) => agents?.map((agent) => (agent.id === changed.id ? changed : agent))),
  });
}

/** Vale a partir da próxima mensagem. */
export function useChooseModel(agentId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (choice: ModelChoice) => request<Agent>("PATCH", `/agents/${encodeURIComponent(agentId)}`, choice),
    onSuccess: (changed) => client.setQueryData<Agent[]>(queryKeys.agents, (agents) => agents?.map((agent) => (agent.id === changed.id ? changed : agent))),
  });
}

export function useDuplicateAgent() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (agentId: string) => request<Agent>("POST", `/agents/${encodeURIComponent(agentId)}/duplicate`),
    // Apps, skills e regras também mudam, porque a cópia tem os mesmos acessos.
    onSuccess: () => client.invalidateQueries(),
  });
}
