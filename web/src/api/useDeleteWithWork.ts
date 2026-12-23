import { useMutation } from "@tanstack/react-query";
import { hasErrorCode, request } from "./client";

/**
 * Apaga uma conversa ou um agente. Se houver mudanças fora de um commit, o servidor recusa,
 * e hasUnsavedWork passa a true. Só então a próxima confirmação descarta esse trabalho.
 */
export function useDeleteWithWork(path: string, onDeleted: () => Promise<void> | void) {
  const mutation = useMutation({
    mutationFn: (discardWork: boolean) => request("DELETE", `${path}${discardWork ? "?discard_work=true" : ""}`),
    onSuccess: onDeleted,
  });
  const hasUnsavedWork = hasErrorCode(mutation.error, "unsaved_work");
  return {
    hasUnsavedWork,
    error: hasUnsavedWork ? null : mutation.error,
    isWorking: mutation.isPending,
    confirm: () => mutation.mutate(hasUnsavedWork),
  };
}
