import { useQuery } from "@tanstack/react-query";
import type { Attachment, Vision } from "../domain/attachment";
import { request, upload } from "./client";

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
