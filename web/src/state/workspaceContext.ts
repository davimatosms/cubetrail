import { createContext, useContext } from "react";
import type { ApprovalDecision } from "../domain/conversation";
import type { Workspace } from "../domain/workspace";

export interface WorkspaceContextValue {
  workspace: Workspace;
  sendMessage: (agentId: string, text: string) => void;
  decideApproval: (agentId: string, approvalId: string, decision: ApprovalDecision) => void;
}

export const WorkspaceContext = createContext<WorkspaceContextValue | null>(null);

export function useWorkspace(): WorkspaceContextValue {
  const value = useContext(WorkspaceContext);
  if (!value) throw new Error("useWorkspace precisa estar dentro de WorkspaceProvider");
  return value;
}
