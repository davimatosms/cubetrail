import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { ApprovalDecision } from "../domain/approval";
import { request } from "./client";

/** Se a resposta for recusada, por exemplo por já ter expirado, a lista é lida de novo. */
export function useDecideApproval() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ approvalId, decision }: { approvalId: string; decision: ApprovalDecision }) =>
      request("POST", `/approvals/${approvalId}/decision`, { decision }),
    onSettled: () => client.invalidateQueries({ queryKey: ["approvals"] }),
  });
}
