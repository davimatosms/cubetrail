import { createContext, useContext } from "react";

export type LiveCommand =
  | { type: "user.message"; thread_id: string; payload: { content: string } }
  | { type: "approval.decision"; thread_id: string; payload: { approval_id: string; decision: "approved" | "rejected" } }
  | { type: "thread.stop"; thread_id: string; payload: Record<string, never> };

export interface LiveConnection {
  isConnected: boolean;
  /** Devolve false quando não há conexão, e então nada foi enviado. */
  sendCommand: (command: LiveCommand) => boolean;
  /** Último comando recusado pelo servidor. */
  commandError: string | null;
  dismissCommandError: () => void;
}

export const LiveContext = createContext<LiveConnection | null>(null);

export function useLive(): LiveConnection {
  const connection = useContext(LiveContext);
  if (!connection) throw new Error("useLive precisa estar dentro de LiveProvider");
  return connection;
}
