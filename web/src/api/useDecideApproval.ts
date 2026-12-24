import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { ApprovalDecision } from "../domain/approval";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** Se a resposta for recusada, por exemplo por já ter expirado, a lista é lida de novo. */
export function useDecideApproval() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ approvalId, decision, always }: { approvalId: string; decision: ApprovalDecision; always?: boolean }) =>
      request("POST", `/approvals/${approvalId}/decision`, { decision, always }),
    onSettled: (_data, _error, { always }) => {
      if (always) void client.invalidateQueries({ queryKey: queryKeys.permissionRules });
      return client.invalidateQueries({ queryKey: ["approvals"] });
    },
  });
}
