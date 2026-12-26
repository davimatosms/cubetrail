import type { Agent } from "./agent";
import type { Approval, ApprovalDescription } from "./approval";
import type { Thread } from "./conversation";

/** Um agente que aparece em volta da câmera. */
export interface IslandEntry {
  agent: Agent;
  thread: Thread;
  approval?: Approval;
  hasFinished: boolean;
}

/** Quem espera pela pessoa vem primeiro, depois quem trabalha, depois quem terminou. Cada agente aparece uma vez. */
export function findIslandEntries(agents: Agent[], threads: Thread[], approvals: Approval[], finishedIds: string[]): IslandEntry[] {
  const entries = new Map<string, IslandEntry>();
  const add = (agentId: string, thread: Thread | undefined, rest: { approval?: Approval; hasFinished: boolean }) => {
    const agent = agents.find(({ id }) => id === agentId);
    if (agent && thread && !entries.has(agentId)) entries.set(agentId, { agent, thread, ...rest });
  };
  for (const approval of approvals) add(approval.agent_id, threads.find(({ id }) => id === approval.thread_id), { approval, hasFinished: false });
  for (const thread of threads) if (thread.busy) add(thread.agent_id, thread, { hasFinished: false });
  for (const thread of threads) if (finishedIds.includes(thread.id)) add(thread.agent_id, thread, { hasFinished: true });
  return [...entries.values()];
}

const MAX_TEXT = 220;
const MAX_LINES = 5;

/** Só se responde na ilha ao que cabe inteiro nela. O resto a pessoa lê na conversa antes de decidir. */
export function canAnswerOnIsland({ question, facts, draft, options }: ApprovalDescription, concern?: string): boolean {
  if (draft !== undefined || options || concern) return false;
  const texts = [question, ...facts.map(({ label, value }) => `${label}: ${value}`)];
  return texts.join("").length <= MAX_TEXT && texts.join("\n").split("\n").length <= MAX_LINES;
}
