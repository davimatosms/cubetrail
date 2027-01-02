import { GitBranch, Undo2, type LucideIcon } from "lucide-react";
import type { ReturnMode } from "../../api/returnToMessage";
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
  ice: "bg-[#51639b]",
  classic: "bg-[#3a4468]",
  orange: "bg-[#b4500c]",
  gold: "bg-[#8a6204]",
  mint: "bg-[#2b7a5c]",
  blush: "bg-[#a8506c]",
};

interface MessageBubbleProps {
  author: "user" | "agent";
  text: string;
  attachments?: Attachment[];
  /** Nome de quem escreveu, quando não é o dono da conversa. */
  authorName?: string;
  agentColor: AgentColor;
  isInterrupted?: boolean;
  /** Ausente quando não dá para voltar, como no meio de uma resposta. */
  onReturn?: (mode: ReturnMode) => void;
}

export function MessageBubble({ author, text, attachments = [], authorName, agentColor, isInterrupted, onReturn }: MessageBubbleProps) {
  if (author === "user") {
    return (
      <div className="group flex max-w-[min(85%,36rem)] flex-col items-end gap-2 self-end">
        <span className="sr-only">You: </span>
        {attachments.map((attachment) => (
          <SentAttachment key={attachment.id} attachment={attachment} />
        ))}
        {text && <p className={`max-w-full rounded-panel px-4 py-2.5 leading-reading wrap-anywhere whitespace-pre-wrap text-white ${USER_BUBBLE_CLASSES[agentColor]}`}>{text}</p>}
        {onReturn && (
          <div className="-my-1 flex gap-1 text-ink-muted opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 pointer-coarse:opacity-100">
            <ReturnButton label="Go back to this message" Icon={Undo2} onClick={() => onReturn("rewind")} />
            <ReturnButton label="Branch from this message" Icon={GitBranch} onClick={() => onReturn("branch")} />
          </div>
        )}
      </div>
    );
  }
  return (
    <div className="flex max-w-[min(92%,44rem)] flex-col items-start self-start">
      {authorName && <p className="mb-1 ml-4 text-label text-ink-muted">{authorName}</p>}
      <div className="max-w-full rounded-panel bg-bubble px-4 py-2.5 leading-reading">
        <span className="sr-only">Agent: </span>
        <MarkdownText text={text} />
      </div>
      {isInterrupted && <p className="mt-1 ml-4 text-label text-ink-muted">Answer interrupted</p>}
    </div>
  );
}

function ReturnButton({ label, Icon, onClick }: { label: string; Icon: LucideIcon; onClick: () => void }) {
  return (
    <button type="button" aria-label={label} title={label} onClick={onClick} className="grid size-7 place-items-center rounded-small hover:bg-card hover:text-ink">
      <Icon size={14} aria-hidden="true" />
    </button>
  );
}
