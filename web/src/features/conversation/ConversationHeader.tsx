import type { Agent } from "../../domain/agent";
import { Mascot } from "../../shared/mascot/Mascot";

interface ConversationHeaderProps {
  agent: Agent;
  isWaitingForUser: boolean;
  isBusy: boolean;
  isThinking?: boolean;
}

export function ConversationHeader({ agent, isWaitingForUser, isBusy, isThinking }: ConversationHeaderProps) {
  const status = isWaitingForUser ? "Waiting for your answer" : isThinking ? "Thinking…" : isBusy ? "Working…" : agent.role;
  return (
    <header className="flex flex-col items-center px-4 pb-3 text-center">
      <Mascot agent={agent} size={76} />
      <h1 className="mt-2 text-[15px] font-semibold">{agent.name}</h1>
      <p role="status" className={`text-[13px] ${isWaitingForUser ? "font-medium text-attention" : "text-ink-muted"}`}>
        {status}
      </p>
    </header>
  );
}
