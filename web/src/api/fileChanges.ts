import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { AnswerChanges, UndoFile } from "../domain/fileUndo";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function useFileChanges(threadId: string) {
  return useQuery({ queryKey: queryKeys.changes(threadId), queryFn: async () => (await request<{ answers: AnswerChanges[] }>("GET", `/threads/${threadId}/changes`)).answers });
}

/** O que aconteceria agora. A pessoa pode ter mudado um arquivo há um segundo, então nunca vem do cache. */
export function useUndoPreview(threadId: string, messageId: string) {
  return useQuery({
    queryKey: queryKeys.undoPreview(threadId, messageId),
    queryFn: async () => (await request<{ files: UndoFile[] }>("GET", `/threads/${threadId}/changes/${messageId}`)).files,
    gcTime: 0,
    staleTime: 0,
  });
}

export function useUndoAnswer(threadId: string, messageId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => request<{ answers: AnswerChanges[] }>("POST", `/threads/${threadId}/changes/${messageId}/undo`),
    onSuccess: ({ answers }) => client.setQueryData(queryKeys.changes(threadId), answers),
    onError: () => client.invalidateQueries({ queryKey: queryKeys.undoPreview(threadId, messageId) }),
  });
}
