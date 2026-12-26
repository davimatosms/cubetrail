import { useQuery } from "@tanstack/react-query";
import { findAgentState, type AgentState } from "../domain/agentState";
import type { Draft, Thread } from "../domain/conversation";
import { findWorkKind, type WorkKind } from "../domain/toolActivity";
import type { ToolInUse } from "./liveEvents";
import { queryKeys } from "./queryKeys";

/**
 * O que o agente faz agora na conversa. Só os eventos escrevem os sinais lidos aqui, então quem
 * tem o histórico aberto pode dizer o que ele mostra mesmo antes do primeiro evento.
 */
export function useAgentState(thread: Thread | undefined, isWaitingForUser: boolean, history?: { isThinking: boolean; toolInUse?: string }): { state: AgentState; work?: WorkKind } {
  const threadId = thread?.id ?? "";
  const { data: isWriting = false } = useQuery({
    queryKey: queryKeys.draft(threadId),
    queryFn: () => null,
    enabled: false,
    select: (draft: Draft | null) => Boolean(draft?.text),
  });
  // Sem valor, a página abriu no meio do trabalho e ainda não se sabe.
  const { data: toolInUse } = useQuery<ToolInUse | null>({ queryKey: queryKeys.toolInUse(threadId), queryFn: () => null, enabled: false });
  // Entre a última resposta e o fim do trabalho não há mais o que pensar.
  const { data: hasAnswered = false } = useQuery<boolean>({ queryKey: queryKeys.hasAnswered(threadId), queryFn: () => false, enabled: false });
  const { data: hasJustFinished = false } = useQuery<boolean>({ queryKey: queryKeys.justFinished(threadId), queryFn: () => false, enabled: false });
  const state = findAgentState({
    isWaitingForUser,
    isBusy: thread?.busy ?? false,
    isThinking: !hasAnswered && (toolInUse === undefined ? (history?.isThinking ?? false) : toolInUse === null && !isWriting),
    hasFailed: thread?.failed ?? false,
    hasJustFinished,
  });
  const tool = toolInUse === undefined ? history?.toolInUse : toolInUse?.name;
  return { state, work: state === "working" && !isWriting && !hasAnswered && tool ? findWorkKind(tool) : undefined };
}
