import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { ApprovalDecision } from "../domain/approval";
import { request } from "./client";
import { queryKeys } from "./queryKeys";

/** Se a resposta for recusada, por exemplo por já ter expirado, a lista é lida de novo. */
export function useDecideApproval() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ approvalId, ...answer }: { approvalId: string; decision: ApprovalDecision; always?: boolean; comment?: string; edits?: Record<string, string> }) =>
      request("POST", `/approvals/${approvalId}/decision`, answer),
    onSettled: (_data, _error, { always }) => {
      if (always) void client.invalidateQueries({ queryKey: queryKeys.permissionRules });
      return client.invalidateQueries({ queryKey: ["approvals"] });
    },
  });
}
