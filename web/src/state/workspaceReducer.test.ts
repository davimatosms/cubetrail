import { createSampleWorkspace } from "../data/createSampleWorkspace";
import { findLatestApproval } from "../domain/conversation";
import { findConversation, type Workspace } from "../domain/workspace";
import { workspaceReducer } from "./workspaceReducer";

const now = new Date(2026, 0, 1, 12, 0);

function getConversation(workspace: Workspace, agentId: string) {
  const conversation = findConversation(workspace, agentId);
  if (!conversation) throw new Error(`Conversa ausente: ${agentId}`);
  return conversation;
}

it("mantém a primeira decisão de uma aprovação", () => {
  const decide = { type: "approvalDecided", agentId: "coder", approvalId: "cod-8" } as const;
  const approved = workspaceReducer(createSampleWorkspace(now), { ...decide, decision: "approved" });
  const decidedAgain = workspaceReducer(approved, { ...decide, decision: "rejected" });
  expect(findLatestApproval(getConversation(decidedAgain, "coder"))?.status).toBe("approved");
});

it("adiciona a mensagem só na conversa do agente e ignora texto vazio", () => {
  const initial = createSampleWorkspace(now);
  const send = { type: "userMessageSent", agentId: "devops", messageId: "nova", sentAt: now } as const;
  const sent = workspaceReducer(initial, { ...send, text: "  Rode os testes  " });
  expect(getConversation(sent, "devops").timeline.at(-1)).toMatchObject({ author: "user", text: "Rode os testes" });
  expect(getConversation(sent, "coder")).toBe(getConversation(initial, "coder"));
  expect(workspaceReducer(initial, { ...send, text: "   " })).toBe(initial);
});
