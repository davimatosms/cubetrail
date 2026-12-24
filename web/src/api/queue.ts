import { useMutation, useQuery } from "@tanstack/react-query";
import type { QueuedMessage } from "../domain/conversation";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

export function useQueue(threadId: string) {
  return useQuery({
    queryKey: queryKeys.queue(threadId),
    queryFn: async () => (await request<{ messages: QueuedMessage[] }>("GET", `/threads/${threadId}/queue`)).messages,
  });
}

type QueueChange = { id: string } & ({ kind: "edit"; content: string } | { kind: "drop" } | { kind: "send" });

/** A lista nova chega pelo evento queue.updated. */
export function useChangeQueue(threadId: string) {
  return useMutation({
    mutationFn: (change: QueueChange) => {
      const path = `/threads/${threadId}/queue/${change.id}`;
      switch (change.kind) {
        case "edit":
          return request<unknown>("PATCH", path, { content: change.content });
        case "drop":
          return request<unknown>("DELETE", path);
        case "send":
          return request<unknown>("POST", `${path}/send`);
      }
    },
  });
}
