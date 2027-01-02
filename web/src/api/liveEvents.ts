import type { InfiniteData, QueryClient } from "@tanstack/react-query";
import type { OllamaDownload } from "./aiProviders";
import type { Approval } from "../domain/approval";
import type { BackgroundCommand, Draft, Message, QueuedMessage, Subtask, Thread, Todo } from "../domain/conversation";
import { refreshProject } from "./projects";
import { queryKeys } from "./queryKeys";

export interface MessagePage {
  messages: Message[];
  has_more: boolean;
}

interface LiveEvent {
  type: string;
  thread_id?: string;
  payload: unknown;
}

/** Por quanto tempo o agente comemora a resposta que acabou de chegar. */
export const JUST_FINISHED_MS = 6000;

/** Ler um arquivo leva milissegundos. Sem um tempo mínimo, ninguém veria o que o agente fez. */
const MIN_TOOL_DISPLAY_MS = 800;

export interface ToolInUse {
  callId: string;
  name: string;
  startedAt: number;
}

/** Leva um evento do servidor para os dados que as telas já estão mostrando. */
export function applyLiveEvent(client: QueryClient, { type, thread_id: threadId = "", payload }: LiveEvent): void {
  switch (type) {
    case "thread.status": {
      const { busy } = payload as { busy: boolean };
      client.setQueryData<Thread[]>(queryKeys.threads, (threads) => threads?.map((thread) => (thread.id === threadId ? { ...thread, busy } : thread)));
      const hasFinished = !busy && client.getQueryData(queryKeys.hasAnswered(threadId)) === true;
      client.setQueryData(queryKeys.justFinished(threadId), hasFinished);
      client.setQueryData(queryKeys.hasAnswered(threadId), false);
      client.setQueryData(queryKeys.toolInUse(threadId), null);
      if (hasFinished) setTimeout(() => client.setQueryData(queryKeys.justFinished(threadId), false), JUST_FINISHED_MS);
      if (!busy) {
        client.setQueryData(queryKeys.draft(threadId), null);
        // Corrige qualquer evento que tenha se cruzado com uma leitura.
        void client.invalidateQueries({ queryKey: queryKeys.messages(threadId) });
        void client.invalidateQueries({ queryKey: queryKeys.changes(threadId) });
      }
      void client.invalidateQueries({ queryKey: queryKeys.threads });
      return;
    }
    case "queue.updated":
      client.setQueryData<QueuedMessage[]>(queryKeys.queue(threadId), (payload as { messages: QueuedMessage[] }).messages);
      return;
    case "thread.rewound":
      for (const queryKey of [queryKeys.messages(threadId), queryKeys.changes(threadId), ["approvals"], queryKeys.threads]) void client.invalidateQueries({ queryKey });
      return;
    case "subtasks.updated":
      client.setQueryData<Subtask[]>(queryKeys.subtasks(threadId), (payload as { subtasks: Subtask[] }).subtasks);
      return;
    case "plan_mode.changed": {
      const { plan_mode } = payload as { plan_mode: boolean };
      client.setQueryData<Thread[]>(queryKeys.threads, (threads) => threads?.map((thread) => (thread.id === threadId ? { ...thread, plan_mode } : thread)));
      return;
    }
    case "todos.updated": {
      const { todos } = payload as { todos: Todo[] };
      client.setQueryData<Thread[]>(queryKeys.threads, (threads) => threads?.map((thread) => (thread.id === threadId ? { ...thread, todos } : thread)));
      return;
    }
    case "browser.updated":
      client.setQueryData<string>(queryKeys.browser(threadId), (payload as { url: string }).url);
      return;
    case "background.updated":
      client.setQueryData<BackgroundCommand[]>(queryKeys.background(threadId), (payload as { commands: BackgroundCommand[] }).commands);
      return;
    case "message.created": {
      const message = payload as Message;
      client.setQueryData<InfiniteData<MessagePage>>(queryKeys.messages(threadId), (data) => appendMessage(data, message));
      client.setQueryData<Draft | null>(queryKeys.draft(threadId), (draft) => (draft?.messageId === message.id ? null : draft));
      // Uma resposta que pede ferramentas ainda não é o fim, e um trabalho que falhou ou parou não terminou.
      if (message.role === "agent" || message.status === "failed")
        client.setQueryData(queryKeys.hasAnswered(threadId), message.status === "complete" && !message.tool_calls?.length && !message.linked_thread_id);
      if (message.role !== "tool") {
        const failed = message.status === "failed";
        client.setQueryData<Thread[]>(queryKeys.threads, (threads) => threads?.map((thread) => (thread.id === threadId ? { ...thread, failed } : thread)));
      }
      // Uma leitura que começou antes deste evento chegaria sem a mensagem.
      if (client.isFetching({ queryKey: queryKeys.messages(threadId) })) void client.invalidateQueries({ queryKey: queryKeys.messages(threadId) });
      void client.invalidateQueries({ queryKey: queryKeys.threads });
      void client.invalidateQueries({ queryKey: queryKeys.activity });
      if (message.role === "tool" && message.attachments?.length) void client.invalidateQueries({ queryKey: queryKeys.createdFiles });
      return;
    }
    // O servidor usa uma ferramenta por vez em cada conversa.
    case "tool.call": {
      const { tool_call_id, tool_name } = payload as { tool_call_id: string; tool_name: string };
      client.setQueryData<ToolInUse>(queryKeys.toolInUse(threadId), { callId: tool_call_id, name: tool_name, startedAt: Date.now() });
      return;
    }
    case "tool.result": {
      const { tool_call_id } = payload as { tool_call_id: string };
      const startedAt = client.getQueryData<ToolInUse | null>(queryKeys.toolInUse(threadId))?.startedAt ?? 0;
      // Outra ferramenta pode ter começado nesse meio-tempo.
      const clear = () => client.setQueryData<ToolInUse | null>(queryKeys.toolInUse(threadId), (tool) => (tool?.callId === tool_call_id ? null : tool));
      setTimeout(clear, Math.max(0, startedAt + MIN_TOOL_DISPLAY_MS - Date.now()));
      return;
    }
    case "message.start": {
      const { message_id, agent_id } = payload as { message_id: string; agent_id: string };
      client.setQueryData<Draft>(queryKeys.draft(threadId), { messageId: message_id, agentId: agent_id, text: "" });
      return;
    }
    case "message.delta": {
      const { message_id, chunk } = payload as { message_id: string; chunk: string };
      client.setQueryData<Draft | null>(queryKeys.draft(threadId), (draft) => (draft?.messageId === message_id ? { ...draft, text: draft.text + chunk } : draft));
      return;
    }
    case "approval.required":
    case "approval.resolved": {
      const approval = payload as Approval;
      client.setQueryData<Approval[]>(queryKeys.threadApprovals(threadId), (approvals) => approvals && replaceById(approvals, approval));
      client.setQueryData<Approval[]>(queryKeys.pendingApprovals, (approvals) =>
        approvals && (approval.status === "pending" ? replaceById(approvals, approval) : approvals.filter(({ id }) => id !== approval.id)),
      );
      void client.invalidateQueries({ queryKey: queryKeys.activity });
      void client.invalidateQueries({ queryKey: queryKeys.schedules });
      return;
    }
    case "schedule.created":
      for (const queryKey of [queryKeys.schedules, queryKeys.threads]) void client.invalidateQueries({ queryKey });
      return;
    case "pages.updated":
      void client.invalidateQueries({ queryKey: queryKeys.pages });
      return;
    case "agents.updated":
      void client.invalidateQueries({ queryKey: queryKeys.agents });
      return;
    case "settings.updated":
      void refreshProject(client);
      return;
    case "schedule.run":
      void client.invalidateQueries({ queryKey: queryKeys.schedules });
      void client.invalidateQueries({ queryKey: queryKeys.activity });
      return;
    case "ollama.download": {
      const download = payload as OllamaDownload;
      const isVisible = download.status === "downloading" || download.status === "failed";
      client.setQueryData<OllamaDownload[]>(queryKeys.downloads, (downloads = []) => {
        const others = downloads.filter(({ model }) => model !== download.model);
        return isVisible ? [...others, download] : others;
      });
      if (download.status === "completed") {
        void client.invalidateQueries({ queryKey: queryKeys.ollamaModels });
        void client.invalidateQueries({ queryKey: queryKeys.onboarding });
      }
      return;
    }
  }
}

/** A primeira página é a mais recente. */
function appendMessage(data: InfiniteData<MessagePage> | undefined, message: Message): InfiniteData<MessagePage> | undefined {
  const [newest, ...older] = data?.pages ?? [];
  if (!data || !newest || newest.messages.some(({ id }) => id === message.id)) return data;
  return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
}

function replaceById<T extends { id: string }>(items: T[], item: T): T[] {
  return items.some(({ id }) => id === item.id) ? items.map((current) => (current.id === item.id ? item : current)) : [...items, item];
}
