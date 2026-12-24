import type { AgentColor } from "../../domain/agent";
import type { Attachment } from "../../domain/attachment";
import { SentAttachment } from "./AttachmentPreview";
import { MarkdownText } from "./MarkdownText";

/** O balão do usuário usa a cor do agente, em um tom que mantém o texto branco legível. */
const USER_BUBBLE_CLASSES: Record<AgentColor, string> = {
  violet: "bg-[#4a3be0]",
  blue: "bg-[#1c66ee]",
  teal: "bg-[#0b766f]",
  pink: "bg-[#b8326f]",
  lime: "bg-[#44720c]",
  red: "bg-[#b92f2f]",
};

interface MessageBubbleProps {
  author: "user" | "agent";
  text: string;
  attachments?: Attachment[];
  /** Nome de quem escreveu, quando não é o dono da conversa. */
  authorName?: string;
  agentColor: AgentColor;
  isInterrupted?: boolean;
}

export function MessageBubble({ author, text, attachments = [], authorName, agentColor, isInterrupted }: MessageBubbleProps) {
  if (author === "user") {
    return (
      <div className="flex max-w-[min(85%,36rem)] flex-col items-end gap-2 self-end">
        <span className="sr-only">You: </span>
        {attachments.map((attachment) => (
          <SentAttachment key={attachment.id} attachment={attachment} />
        ))}
        {text && <p className={`max-w-full rounded-[20px] px-4 py-2.5 leading-[22px] wrap-anywhere whitespace-pre-wrap text-white ${USER_BUBBLE_CLASSES[agentColor]}`}>{text}</p>}
      </div>
    );
  }
  return (
    <div className="flex max-w-[min(92%,44rem)] flex-col items-start self-start">
      {authorName && <p className="mb-1 ml-4 text-xs text-ink-muted">{authorName}</p>}
      <div className="max-w-full rounded-[20px] bg-bubble px-4 py-2.5 leading-[22px]">
        <span className="sr-only">Agent: </span>
        <MarkdownText text={text} />
      </div>
      {isInterrupted && <p className="mt-1 ml-4 text-xs text-ink-muted">Answer interrupted</p>}
    </div>
  );
}
