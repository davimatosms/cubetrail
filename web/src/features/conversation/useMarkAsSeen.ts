import { useEffect, useEffectEvent } from "react";
import { useArrangeAgent } from "../../api/team";
import type { Agent } from "../../domain/agent";
import { hasNews, type Thread } from "../../domain/conversation";

/** Abrir o agente, ou voltar para a janela com ele aberto, conta como ler. */
export function useMarkAsSeen(agent: Agent, latestThread: Thread | undefined) {
  const { mutate } = useArrangeAgent();
  const markAsSeen = useEffectEvent(() => {
    if (document.visibilityState === "visible" && hasNews(latestThread, agent.seen_at)) mutate({ agentId: agent.id, unread: false });
  });

  // seen_at fica de fora: "Mark as unread" vale mesmo com o agente aberto.
  useEffect(() => {
    markAsSeen();
    document.addEventListener("visibilitychange", markAsSeen);
    return () => document.removeEventListener("visibilitychange", markAsSeen);
  }, [agent.id, latestThread?.updated_at, latestThread?.busy]);
}
