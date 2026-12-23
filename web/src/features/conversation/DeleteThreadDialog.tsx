import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";
import { queryKeys } from "../../api/queryKeys";
import { useDeleteWithWork } from "../../api/useDeleteWithWork";
import type { Thread } from "../../domain/conversation";
import { buildAgentPath } from "../../routes";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";

export function DeleteThreadDialog({ agentId, thread, onClose }: { agentId: string; thread: Thread; onClose: () => void }) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const { hasUnsavedWork, error, isWorking, confirm } = useDeleteWithWork(`/threads/${thread.id}`, async () => {
    onClose();
    client.setQueryData<Thread[]>(queryKeys.threads, (threads) => threads?.filter(({ id }) => id !== thread.id));
    await navigate(buildAgentPath(agentId), { replace: true });
  });

  return (
    <ConfirmDialog title={`Apagar “${thread.title}”?`} confirmLabel={hasUnsavedWork ? "Apagar e perder as mudanças" : "Apagar"} isWorking={isWorking} error={error} onConfirm={confirm} onClose={onClose}>
      {hasUnsavedWork ? "Esta conversa tem mudanças em arquivos que ainda não estão em um commit. Elas serão perdidas para sempre." : "As mensagens serão apagadas para sempre."}
    </ConfirmDialog>
  );
}
