import type { Attachment } from "./attachment";

export type MessageRole = "user" | "agent" | "tool" | "event";
export type MessageStatus = "complete" | "stopped" | "failed";

export interface Thread {
  id: string;
  agent_id: string;
  project_id: string;
  title: string;
  created_at: string;
  updated_at: string;
  busy: boolean;
  todos?: Todo[];
  /** Os agentes só leem até a pessoa aprovar um plano. */
  plan_mode?: boolean;
  preview?: string;
  preview_role?: MessageRole;
  /** O agente que passou o último trabalho. Ausente quando foi a pessoa. */
  task_from?: string;
  /** O último trabalho terminou em erro. Só vem na lista. */
  failed?: boolean;
}

/** Uma parte do trabalho feita ao mesmo tempo que outras. */
export interface Subtask {
  id: string;
  title: string;
  status: "running" | "done" | "failed";
}

/** Um passo do trabalho, na lista que o agente mantém. */
export interface Todo {
  text: string;
  status: "pending" | "in_progress" | "done";
}

export interface ToolCall {
  id: string;
  name: string;
  arguments: unknown;
}

export interface Message {
  id: string;
  position: number;
  thread_id: string;
  role: MessageRole;
  agent_id?: string;
  content: string;
  attachments?: Attachment[];
  tool_calls?: ToolCall[];
  tool_call_id?: string;
  /** A outra conversa de uma tarefa passada entre agentes. */
  linked_thread_id?: string;
  status: MessageStatus;
  /** Em uma resposta, a versão exata que respondeu. */
  model?: string;
  created_at: string;
}

/** Resposta que ainda está sendo escrita. */
export interface Draft {
  messageId: string;
  agentId: string;
  text: string;
}

const TITLE_LENGTH = 60;

/** A conversa ganha o nome da primeira mensagem, até a pessoa escolher outro. */
export function buildThreadTitle(firstMessage: string): string {
  const line = firstMessage.trim().replace(/\s+/g, " ");
  return line.length > TITLE_LENGTH ? `${line.slice(0, TITLE_LENGTH - 1).trimEnd()}…` : line;
}

/** Enquanto o agente trabalha, só é novidade o que a pessoa não pediu ali. */
export function hasNews(latestThread: Thread | undefined, seenAt: string): boolean {
  return latestThread !== undefined && (!latestThread.busy || latestThread.task_from !== undefined) && new Date(latestThread.updated_at) > new Date(seenAt);
}

export function describePreview(thread: Thread): string {
  if (!thread.preview) return thread.title;
  return thread.preview_role === "user" ? `You: ${thread.preview}` : thread.preview;
}

/** As conversas chegam ordenadas, então a primeira de cada agente é a mais recente. Sem projeto, traz as de todos. */
export function findThreadsOfAgent(threads: Thread[], agentId: string, projectId?: string): Thread[] {
  return threads.filter((thread) => thread.agent_id === agentId && (projectId === undefined || thread.project_id === projectId));
}

/** O que a pessoa escreveu enquanto um agente trabalhava e ninguém leu ainda. */
export interface QueuedMessage {
  id: string;
  content: string;
  attachments?: Attachment[];
  /** Entra no trabalho em andamento, em vez de esperar o fim. */
  steer: boolean;
  created_at: string;
}

/** Um comando que continua rodando enquanto a conversa segue. */
export interface BackgroundCommand {
  id: string;
  command: string;
  running: boolean;
  /** -1 quando foi parado. */
  exit_code: number;
}
