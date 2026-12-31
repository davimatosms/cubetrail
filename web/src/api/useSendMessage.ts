import { useQueryClient } from "@tanstack/react-query";
import { useRef, useState } from "react";
import { useNavigate } from "react-router";
import { buildThreadTitle, type Thread } from "../domain/conversation";
import { buildThreadPath } from "../routes";
import { uploadAttachment } from "./attachments";
import { ApiError, request } from "./client";
import { useLive } from "./liveContext";
import { queryKeys } from "./queryKeys";

/** Envia para a conversa aberta ou, na primeira mensagem, cria a conversa antes. Sem `onCreated`, vai para a conversa nova. */
export function useSendMessage(agentId: string, thread: Thread | undefined, startsInPlanMode: boolean, onCreated?: (thread: Thread) => void) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const { isConnected, sendCommand } = useLive();
  const [error, setError] = useState<unknown>(null);
  /** Criada em um envio que falhou depois, para a nova tentativa não criar outra. */
  const created = useRef<Thread>(undefined);

  async function sendMessage(text: string, files: File[]): Promise<boolean> {
    setError(null);
    try {
      if (!isConnected) throw new ApiError("No connection. Your message is still here, try again in a moment.", "offline");
      const unsent = created.current?.agent_id === agentId ? created.current : undefined;
      const target = thread ?? unsent ?? (await request<Thread>("POST", "/threads", { agent_id: agentId, title: buildThreadTitle(text || (files[0]?.name ?? "")), plan_mode: startsInPlanMode || undefined }));
      created.current = target;
      const attachments = await Promise.all(files.map((file) => uploadAttachment(target.id, file)));
      const payload = { content: text, attachment_ids: attachments.map(({ id }) => id) };
      if (!sendCommand({ type: "user.message", thread_id: target.id, payload })) {
        throw new ApiError("The connection dropped before sending. Try again.", "offline");
      }
      created.current = undefined;
      if (!thread) {
        client.setQueryData<Thread[]>(queryKeys.threads, (threads = []) => [target, ...threads.filter(({ id }) => id !== target.id)]);
        if (onCreated) onCreated(target);
        else await navigate(buildThreadPath(agentId, target.id), { replace: true });
      }
      return true;
    } catch (failure) {
      setError(failure);
      return false;
    }
  }

  return { sendMessage, error };
}
