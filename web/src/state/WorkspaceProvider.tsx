import { useMemo, useReducer, type ReactNode } from "react";
import type { Workspace } from "../domain/workspace";
import { WorkspaceContext, type WorkspaceContextValue } from "./workspaceContext";
import { workspaceReducer } from "./workspaceReducer";

interface WorkspaceProviderProps {
  initialWorkspace: Workspace;
  children: ReactNode;
}

export function WorkspaceProvider({ initialWorkspace, children }: WorkspaceProviderProps) {
  const [workspace, dispatch] = useReducer(workspaceReducer, initialWorkspace);

  const value = useMemo<WorkspaceContextValue>(
    () => ({
      workspace,
      sendMessage: (agentId, text) =>
        dispatch({ type: "userMessageSent", agentId, text, messageId: crypto.randomUUID(), sentAt: new Date() }),
      decideApproval: (agentId, approvalId, decision) => dispatch({ type: "approvalDecided", agentId, approvalId, decision }),
    }),
    [workspace],
  );

  return <WorkspaceContext value={value}>{children}</WorkspaceContext>;
}
