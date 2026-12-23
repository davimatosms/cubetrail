import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useRef } from "react";
import { request } from "../../api/client";
import { queryKeys } from "../../api/queryKeys";
import type { Agent } from "../../domain/agent";
import type { Connection } from "../../domain/connection";
import { pickAgentFields, type AgentDraft } from "./agentDraft";

/**
 * Salva o agente, seus arquivos e os apps liberados. Se um passo falhar depois de o agente ter
 * sido criado, tentar de novo continua do mesmo agente, em vez de criar outro.
 */
export function useSaveAgent(initial: AgentDraft, connections: Connection[], existingId?: string) {
  const client = useQueryClient();
  const agentIdRef = useRef(existingId);

  return useMutation({
    mutationFn: async (draft: AgentDraft): Promise<Agent> => {
      const { instructions, memory, connectionIds } = draft;
      const fields = pickAgentFields(draft);
      const agentId = agentIdRef.current;
      const agent = agentId ? await request<Agent>("PATCH", `/agents/${agentId}`, fields) : await request<Agent>("POST", "/agents", fields);
      agentIdRef.current = agent.id;

      if (instructions !== initial.instructions) await request("PUT", `/agents/${agent.id}/soul`, { content: instructions });
      if (memory !== initial.memory) await request("PUT", `/agents/${agent.id}/memory`, { content: memory });
      for (const { id, agent_ids } of connections) {
        const isAllowed = connectionIds.includes(id);
        if (isAllowed === agent_ids.includes(agent.id)) continue;
        const allowed = isAllowed ? [...agent_ids, agent.id] : agent_ids.filter((other) => other !== agent.id);
        await request("PUT", `/connections/${id}/agents`, { agent_ids: allowed });
      }
      return agent;
    },
    onSettled: () =>
      Promise.all(
        [queryKeys.agents, queryKeys.connections, queryKeys.soul(agentIdRef.current ?? ""), queryKeys.memory(agentIdRef.current ?? "")].map((queryKey) => client.invalidateQueries({ queryKey })),
      ),
  });
}
