import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { useNavigate } from "react-router";
import { buildThreadTitle, type Thread } from "../domain/conversation";
import { buildThreadPath } from "../routes";
import { ApiError, request } from "./client";
import { useLive } from "./liveContext";
import { queryKeys } from "./queryKeys";

/** Envia para a conversa aberta ou, na primeira mensagem, cria a conversa antes. */
export function useSendMessage(agentId: string, thread: Thread | undefined) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const { isConnected, sendCommand } = useLive();
  const [error, setError] = useState<unknown>(null);

  async function sendMessage(text: string): Promise<boolean> {
    setError(null);
    try {
      if (!isConnected) throw new ApiError("No connection. Your message is still here, try again in a moment.", "offline");
      const target = thread ?? (await request<Thread>("POST", "/threads", { agent_id: agentId, title: buildThreadTitle(text) }));
      if (!sendCommand({ type: "user.message", thread_id: target.id, payload: { content: text } })) {
        throw new ApiError("The connection dropped before sending. Try again.", "offline");
      }
      if (!thread) {
        client.setQueryData<Thread[]>(queryKeys.threads, (threads = []) => [target, ...threads]);
        await navigate(buildThreadPath(agentId, target.id), { replace: true });
      }
      return true;
    } catch (failure) {
      setError(failure);
      return false;
    }
  }

  return { sendMessage, error };
}
