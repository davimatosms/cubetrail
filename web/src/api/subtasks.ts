import { useQuery } from "@tanstack/react-query";
import type { Subtask } from "../domain/conversation";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** Partes em andamento. A lista nova chega pelo evento subtasks.updated. */
export function useSubtasks(threadId: string) {
  return useQuery({
    queryKey: queryKeys.subtasks(threadId),
    queryFn: async () => (await request<{ subtasks: Subtask[] }>("GET", `/threads/${threadId}/subtasks`)).subtasks,
  });
}
