import type { Agent } from "./agent";

export const CAMP_SIZE = 12;

/** Quem aparece no acampamento, na ordem da lista de agentes. Quem espera a pessoa nunca fica de fora. */
export function chooseCampTeam(agents: Agent[], waitingIds: Set<string>): { team: Agent[]; leftOut: number } {
  const present = agents.filter(({ id, hidden }) => !hidden || waitingIds.has(id));
  const chosen = new Set([...present].sort((a, b) => Number(waitingIds.has(b.id)) - Number(waitingIds.has(a.id))).slice(0, CAMP_SIZE));
  return { team: present.filter((agent) => chosen.has(agent)), leftOut: present.length - chosen.size };
}
