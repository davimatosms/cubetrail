import type { Agent } from "../../domain/agent";
import type { Attachment } from "../../domain/attachment";
import type { TimelineItem } from "../../domain/timeline";
import type { FileChange } from "../../domain/fileChange";
import { formatDay } from "../../shared/time/formatActivityTime";
import { ApprovalCard } from "../approvals/ApprovalCard";
import { ShownFile } from "./AttachmentPreview";
import { DelegatedTask, ThreadLink } from "./DelegatedTask";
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
}

export function TimelineEntry({ item, owner, agents, onOpenFiles, onPreview, onReturn }: TimelineEntryProps) {
  switch (item.type) {
    case "day":
      return <p className="self-center text-xs text-ink-muted">{formatDay(item.date, new Date())}</p>;
    case "message": {
      const isGuest = item.author === "agent" && item.agentId !== owner.id;
      const authorName = isGuest ? (agents.find(({ id }) => id === item.agentId)?.name ?? "Another agent") : undefined;
      return <MessageBubble author={item.author} text={item.text} attachments={item.attachments} authorName={authorName} agentColor={owner.color} isInterrupted={item.isInterrupted} onReturn={onReturn && !isPhone() ? ((mode) => onReturn({ mode, message: item })) : undefined} />;
    }
    case "event":
      return (
        <p className={`self-center text-center text-[13px] wrap-anywhere ${item.isFailure ? "text-danger" : "text-ink-muted"}`}>
          {item.text}
          {item.linkedThreadId && <ThreadLink threadId={item.linkedThreadId}>Open conversation</ThreadLink>}
        </p>
      );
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
          <ApprovalCard approval={item.approval} onOpenFiles={onOpenFiles} />
          <ShownFiles files={item.attachments} onPreview={onPreview} />
        </>
      );
  }
}

function ShownFiles({ files = [], onPreview }: { files?: Attachment[]; onPreview: (file: Attachment) => void }) {
  return files.map((file) => (
    <div key={file.id} className="max-w-lg self-start">
      <ShownFile file={file} onOpen={() => onPreview(file)} />
    </div>
  ));
}
