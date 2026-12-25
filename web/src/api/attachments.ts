import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import type { Attachment, CreatedFile, Vision } from "../domain/attachment";
import { request, requestText, upload } from "./client";
import { queryKeys } from "./queryKeys";

export function uploadAttachment(threadId: string, file: File): Promise<Attachment> {
  return upload(`/threads/${threadId}/attachments`, file);
}

export function buildAttachmentUrl(id: string): string {
  return `/api/attachments/${id}`;
}

/** Só pergunta quando há arquivos, porque depende do modelo escolhido naquele momento. */
export function useVision(agentId: string, isEnabled: boolean) {
  return useQuery({ queryKey: ["vision", agentId], queryFn: () => request<Vision>("GET", `/agents/${agentId}/vision`), enabled: isEnabled, staleTime: 0, retry: false });
}

/** O conteúdo de um arquivo nunca muda, então basta ler uma vez. */
export function useAttachmentText(id: string, isEnabled: boolean) {
  return useQuery({ queryKey: ["attachment-text", id], queryFn: () => requestText(`/attachments/${id}`), enabled: isEnabled, staleTime: Infinity });
}

interface CreatedFilesPage {
  files: CreatedFile[];
  next_before: number;
}

export function useCreatedFiles(agentId: string) {
  return useInfiniteQuery({
    queryKey: [...queryKeys.createdFiles, agentId],
    queryFn: ({ pageParam }) => request<CreatedFilesPage>("GET", `/files?${new URLSearchParams({ agent_id: agentId, before: String(pageParam) }).toString()}`),
    initialPageParam: 0,
    getNextPageParam: ({ next_before }) => next_before || undefined,
    staleTime: 0,
  });
}
