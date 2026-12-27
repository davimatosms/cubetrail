import { useInfiniteQuery, useMutation, useQuery, type InfiniteData } from "@tanstack/react-query";
import { sortTeam, type Agent } from "../domain/agent";
import type { Approval } from "../domain/approval";
import type { Draft, Thread } from "../domain/conversation";
import { request } from "./client";
import type { MessagePage } from "./liveEvents";
import { queryKeys } from "./queryKeys";

export function useAgents() {
  return useQuery({ queryKey: queryKeys.agents, queryFn: async () => (await request<{ agents: Agent[] }>("GET", "/agents")).agents, select: sortTeam });
}

export function useThreads() {
  return useQuery({ queryKey: queryKeys.threads, queryFn: async () => (await request<{ threads: Thread[] }>("GET", "/threads")).threads });
}

export function usePendingApprovals() {
  return useQuery({
    queryKey: queryKeys.pendingApprovals,
    queryFn: async () => (await request<{ approvals: Approval[] }>("GET", "/approvals")).approvals,
  });
}

export function useThreadApprovals(threadId: string) {
  return useQuery({
    queryKey: queryKeys.threadApprovals(threadId),
    queryFn: async () => (await request<{ approvals: Approval[] }>("GET", `/threads/${threadId}/approvals`)).approvals,
  });
}

export function useMessages(threadId: string) {
  return useInfiniteQuery({
    queryKey: queryKeys.messages(threadId),
    initialPageParam: 0,
    queryFn: ({ pageParam }) => request<MessagePage>("GET", `/threads/${threadId}/messages${pageParam ? `?before=${pageParam}` : ""}`),
    getNextPageParam: (page) => (page.has_more ? page.messages[0]?.position : undefined),
  });
}

/** A lista some da tela pelo evento todos.updated. */
export function useDismissTodos(threadId: string | undefined) {
  return useMutation({ mutationFn: () => request("DELETE", `/threads/${threadId}/todos`) });
}

/** O modelo da última resposta do agente, entre as mensagens que a conversa já carregou. */
export function useLastModel(threadId: string | undefined, agentId: string): string | undefined {
  const { data } = useQuery<InfiniteData<MessagePage>>({ queryKey: queryKeys.messages(threadId ?? ""), enabled: false });
  const messages = data?.pages.flatMap((page) => page.messages) ?? [];
  // As páginas chegam da mais nova para a mais antiga, então a posição decide.
  return messages.filter(({ role, agent_id, model }) => role === "agent" && agent_id === agentId && model).sort((a, b) => b.position - a.position)[0]?.model;
}

/** Só os eventos escrevem aqui, então não há o que buscar. */
export function useDraft(threadId: string): Draft | null {
  const { data } = useQuery<Draft | null>({ queryKey: queryKeys.draft(threadId), queryFn: () => null, enabled: false, initialData: null });
  return data;
}
