import type { Agent } from "../../domain/agent";
import type { Approval } from "../../domain/approval";
import type { Attachment } from "../../domain/attachment";
import type { TimelineItem } from "../../domain/timeline";
import type { FileChange } from "../../domain/fileChange";
import { formatDay } from "../../shared/time/formatActivityTime";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { ApprovalCard } from "../approvals/ApprovalCard";
import { ShownFile } from "./AttachmentPreview";
import { DelegatedTask, ThreadLink } from "./DelegatedTask";
import { HandoffCard } from "./HandoffCard";
import { MessageBubble } from "./MessageBubble";
import { isPhone } from "../../domain/phone";
import type { ReturnRequest } from "./ReturnDialog";
import { ThinkingBubble } from "./ThinkingBubble";
import { ToolActivityLine } from "./ToolActivityLine";

interface TimelineEntryProps {
  item: TimelineItem;
  owner: Agent;
  agents: Agent[];
  onOpenFiles: (files: FileChange[]) => void;
  onPreview: (file: Attachment) => void;
  onReturn?: (request: ReturnRequest) => void;
  /** O pedido que responde ao teclado. */
  nextApprovalId?: string;
}

export function TimelineEntry({ item, owner, agents, onOpenFiles, onPreview, onReturn, nextApprovalId }: TimelineEntryProps) {
  switch (item.type) {
    case "day":
      return <p className="self-center text-label text-ink-muted">{formatDay(item.date, new Date())}</p>;
    case "message": {
      const isGuest = item.author === "agent" && item.agentId !== owner.id;
      const authorName = isGuest ? (agents.find(({ id }) => id === item.agentId)?.name ?? "Another agent") : undefined;
      return <MessageBubble author={item.author} text={item.text} attachments={item.attachments} authorName={authorName} agentColor={owner.color} isInterrupted={item.isInterrupted} onReturn={onReturn && !isPhone() ? ((mode) => onReturn({ mode, message: item })) : undefined} />;
    }
    case "event":
      return (
        <p className={`self-center text-center text-detail wrap-anywhere ${item.isFailure ? "text-danger" : "text-ink-muted"}`}>
          {item.text}
          {item.linkedThreadId && <ThreadLink threadId={item.linkedThreadId}>Open conversation</ThreadLink>}
        </p>
      );
    case "handoff":
      return <HandoffCard handoff={item.handoff} agents={agents} fallback={item.text} />;
    case "task":
      return <DelegatedTask author={agents.find(({ id }) => id === item.agentId)} text={item.text} originThreadId={item.originThreadId} />;
    case "thinking":
      return <ThinkingBubble />;
    case "toolActivity":
      return (
        <>
          <ToolActivityLine text={item.text} status={item.status} output={item.output} />
          <ShownFiles files={item.attachments} onPreview={onPreview} />
        </>
      );
    case "approval":
      return (
        <>
          <ApprovalRequest approval={item.approval} author={agents.find(({ id }) => id === item.approval.agent_id)} onOpenFiles={onOpenFiles} hasShortcuts={item.approval.id === nextApprovalId} />
          <ShownFiles files={item.attachments} onPreview={onPreview} />
        </>
      );
  }
}

interface ApprovalRequestProps {
  approval: Approval;
  author: Agent | undefined;
  onOpenFiles: (files: FileChange[]) => void;
  hasShortcuts: boolean;
}

function ApprovalRequest({ approval, author, onOpenFiles, hasShortcuts }: ApprovalRequestProps) {
  return (
    <div className="flex items-start gap-3.5">
      {author && <AgentAvatar agent={author} size={44} state={approval.status === "pending" ? "waiting" : "idle"} isCalm />}
      <ApprovalCard approval={approval} onOpenFiles={onOpenFiles} hasShortcuts={hasShortcuts} />
    </div>
  );
}

function ShownFiles({ files = [], onPreview }: { files?: Attachment[]; onPreview: (file: Attachment) => void }) {
  return files.map((file) => (
    <div key={file.id} className="max-w-lg self-start">
      <ShownFile file={file} onOpen={() => onPreview(file)} />
    </div>
  ));
}
