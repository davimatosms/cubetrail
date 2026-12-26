import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { LiveContext, type LiveCommand } from "./liveContext";
import { applyLiveEvent } from "./liveEvents";
import { queryKeys } from "./queryKeys";
import { isRelayed, openRelaySocket, type RelaySocket } from "./relay";

type LiveSocket = WebSocket | RelaySocket;

const FIRST_RETRY_MS = 500;
const MAX_RETRY_MS = 8000;

/** Mantém o WebSocket aberto e atualiza os dados conforme os eventos chegam. */
export function LiveProvider({ children }: { children: ReactNode }) {
  const client = useQueryClient();
  const socketRef = useRef<LiveSocket | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [commandError, setCommandError] = useState<string | null>(null);

  useEffect(() => {
    let retryTimer: ReturnType<typeof setTimeout> | undefined;
    let retryDelay = FIRST_RETRY_MS;
    let isClosed = false;

    function connect() {
      const socket: LiveSocket = isRelayed() ? openRelaySocket() : new WebSocket(`${window.location.origin.replace(/^http/, "ws")}/api/ws`);
      socketRef.current = socket;
      socket.onopen = () => {
        retryDelay = FIRST_RETRY_MS;
        setIsConnected(true);
        // O servidor não repete o que aconteceu enquanto não havia conexão.
        for (const signal of ["draft", "is-using-tool", "has-answered"]) client.removeQueries({ queryKey: [signal] });
        void client.invalidateQueries();
      };
      socket.onmessage = ({ data }: { data: unknown }) => {
        const event = JSON.parse(String(data)) as { type: string; thread_id?: string; payload: { message: string } };
        if (event.type === "command.error") setCommandError(event.payload.message);
        else applyLiveEvent(client, event);
      };
      socket.onclose = () => {
        if (isClosed) return;
        setIsConnected(false);
        // No celular, é assim que a tela descobre que perdeu o acesso.
        if (isRelayed()) void client.invalidateQueries({ queryKey: queryKeys.agents });
        retryTimer = setTimeout(connect, retryDelay);
        retryDelay = Math.min(retryDelay * 2, MAX_RETRY_MS);
      };
    }

    connect();
    return () => {
      isClosed = true;
      clearTimeout(retryTimer);
      socketRef.current?.close();
    };
  }, [client]);

  const sendCommand = useCallback((command: LiveCommand) => {
    if (socketRef.current?.readyState !== WebSocket.OPEN) return false;
    setCommandError(null);
    socketRef.current.send(JSON.stringify(command));
    return true;
  }, []);

  const connection = useMemo(
    () => ({ isConnected, sendCommand, commandError, dismissCommandError: () => setCommandError(null) }),
    [isConnected, sendCommand, commandError],
  );
  return <LiveContext value={connection}>{children}</LiveContext>;
}
