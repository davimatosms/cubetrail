import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Thread } from "../domain/conversation";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** Voltar apaga a mensagem e as seguintes. Ramificar copia o que veio antes para outra conversa. */
export type ReturnMode = "rewind" | "branch";

export function useReturnToMessage(threadId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ mode, messageId }: { mode: ReturnMode; messageId: string }) => request<Thread>("POST", `/threads/${threadId}/${mode}`, { message_id: messageId }),
    onSuccess: (thread) => {
      // A conversa nova precisa estar na lista antes de a tela abrir. Entra no fim porque a
      // primeira é a que /agents/:id mostra, e trocá-la agora desmontaria a tela atual.
      client.setQueryData<Thread[]>(queryKeys.threads, (threads = []) =>
        threads.some(({ id }) => id === thread.id) ? threads.map((other) => (other.id === thread.id ? thread : other)) : [...threads, thread],
      );
      return Promise.all([client.invalidateQueries({ queryKey: queryKeys.messages(threadId) }), client.invalidateQueries({ queryKey: ["approvals"] })]);
    },
  });
}
