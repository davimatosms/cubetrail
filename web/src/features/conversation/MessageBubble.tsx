import type { AgentColor } from "../../domain/agent";
import type { MessageItem } from "../../domain/conversation";

/** O balão do usuário usa a cor do agente, em um tom que mantém o texto branco legível. */
const USER_BUBBLE_CLASSES: Record<AgentColor, string> = {
  violet: "bg-[#4a3be0]",
  blue: "bg-[#1c66ee]",
  teal: "bg-[#0b766f]",
  pink: "bg-[#b8326f]",
};

interface MessageBubbleProps {
  message: MessageItem;
  agentColor: AgentColor;
}

export function MessageBubble({ message, agentColor }: MessageBubbleProps) {
  const isFromUser = message.author === "user";
  const alignment = isFromUser ? `self-end text-white ${USER_BUBBLE_CLASSES[agentColor]}` : "self-start bg-bubble";

  return (
    <p className={`max-w-[min(85%,24rem)] rounded-[20px] px-4 py-2.5 leading-[22px] break-words whitespace-pre-wrap ${alignment}`}>
      <span className="sr-only">{isFromUser ? "Você: " : "Agente: "}</span>
      {message.text}
    </p>
  );
}
