import { useMutation, useQuery } from "@tanstack/react-query";
import type { BackgroundCommand } from "../domain/conversation";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

const OUTPUT_REFRESH_MS = 2000;

/** A lista nova chega pelo evento background.updated. */
export function useBackgroundCommands(threadId: string) {
  return useQuery({
    queryKey: queryKeys.background(threadId),
    queryFn: async () => (await request<{ commands: BackgroundCommand[] }>("GET", `/threads/${threadId}/background`)).commands,
  });
}

export function useBackgroundOutput(threadId: string, commandId: string) {
  return useQuery({
    queryKey: [...queryKeys.background(threadId), commandId],
    queryFn: async () => (await request<{ output: string }>("GET", `/threads/${threadId}/background/${commandId}/output`)).output,
    refetchInterval: OUTPUT_REFRESH_MS,
  });
}

export function useStopBackground(threadId: string) {
  return useMutation({
    mutationFn: (ids: string[]) => Promise.all(ids.map((id) => request<unknown>("POST", `/threads/${threadId}/background/${id}/stop`))),
  });
}
