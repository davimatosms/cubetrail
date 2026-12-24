import type { Agent } from "./agent";
import type { MessageRole, Thread } from "./conversation";

export interface FoundMessage {
  position: number;
  thread_id: string;
  role: MessageRole;
  snippet: { text: string; is_match: boolean }[];
  created_at: string;
}

export type SearchResult =
  | { kind: "agent"; id: string; agent: Agent }
  | { kind: "conversation"; id: string; agent: Agent; thread: Thread }
  | { kind: "message"; id: string; agent: Agent; thread: Thread; message: FoundMessage };

const MAX_CONVERSATIONS = 5;

/** Sem texto, mostra os agentes e as conversas mais recentes. */
export function buildResults(text: string, agents: Agent[], threads: Thread[], messages: FoundMessage[]): SearchResult[] {
  const words = normalize(text).split(/\s+/).filter(Boolean);
  const matches = (value: string) => words.every((word) => normalize(value).includes(word));
  const agentOf = new Map(agents.map((agent) => [agent.id, agent]));
  const threadOf = new Map(threads.map((thread) => [thread.id, thread]));

  const results: SearchResult[] = agents.filter(({ name, role }) => matches(`${name} ${role}`)).map((agent) => ({ kind: "agent", id: `agent-${agent.id}`, agent }));
  const recent = threads.filter(({ title }) => matches(title)).toSorted((first, second) => second.updated_at.localeCompare(first.updated_at));
  for (const thread of recent.slice(0, MAX_CONVERSATIONS)) {
    const agent = agentOf.get(thread.agent_id);
    if (agent) results.push({ kind: "conversation", id: `conversation-${thread.id}`, agent, thread });
  }
  for (const message of words.length ? messages : []) {
    const thread = threadOf.get(message.thread_id);
    const agent = thread && agentOf.get(thread.agent_id);
    if (agent) results.push({ kind: "message", id: `message-${message.position}`, agent, thread, message });
  }
  return results;
}

/** A busca de mensagens também ignora acentos e maiúsculas. */
function normalize(text: string): string {
  return text.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();
}
