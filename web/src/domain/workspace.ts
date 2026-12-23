import type { Agent } from "./agent";
import type { Conversation } from "./conversation";

export interface Workspace {
  agents: Agent[];
  conversations: Conversation[];
}

export function findAgent(workspace: Workspace, agentId: string): Agent | undefined {
  return workspace.agents.find((agent) => agent.id === agentId);
}

export function findConversation(workspace: Workspace, agentId: string): Conversation | undefined {
  return workspace.conversations.find((conversation) => conversation.agentId === agentId);
}
