import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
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

/** Só os eventos escrevem aqui, então não há o que buscar. */
export function useDraft(threadId: string): Draft | null {
  const { data } = useQuery<Draft | null>({ queryKey: queryKeys.draft(threadId), queryFn: () => null, enabled: false, initialData: null });
  return data;
}
