import { ChevronDown, Pencil, Settings2, SquarePen, Trash2, Upload } from "lucide-react";
import { useState } from "react";
import { useNavigate } from "react-router";
import type { Agent } from "../../domain/agent";
import type { Thread } from "../../domain/conversation";
import { isPhone } from "../../domain/phone";
import { buildEditAgentPath, buildNewThreadPath, buildThreadPath } from "../../routes";
import { Menu, MenuItem } from "../../shared/ui/Menu";
import { formatActivityTime } from "../../shared/time/formatActivityTime";
import { DeleteThreadDialog } from "./DeleteThreadDialog";
import { ExportContextDialog } from "./ExportContextDialog";
import { RenameThreadDialog } from "./RenameThreadDialog";

interface ThreadBarProps {
  agent: Agent;
  thread: Thread | undefined;
  agentThreads: Thread[];
}

/** Escolha da conversa, no alto da tela. */
export function ThreadBar({ agent, thread, agentThreads }: ThreadBarProps) {
  const navigate = useNavigate();
  const [openDialog, setOpenDialog] = useState<"rename" | "export" | "delete" | null>(null);

  return (
    <div className="flex items-center justify-between gap-2 px-3 pt-3">
      {agentThreads.length > 0 ? (
        <Menu
          label="Conversations"
          triggerClassName="flex max-w-full items-center gap-1.5 rounded-field px-3 py-2 text-detail text-ink-muted hover:bg-card hover:text-ink"
          trigger={
            <>
              <span className="truncate">{thread?.title ?? "New conversation"}</span>
              <ChevronDown size={14} aria-hidden="true" className="shrink-0" />
            </>
          }
        >
          {agentThreads.map((option) => (
            <MenuItem key={option.id} isCurrent={option.id === thread?.id} onSelect={() => void navigate(buildThreadPath(agent.id, option.id))}>
              <span className="min-w-0 flex-1 truncate">{option.title}</span>
              <span className="shrink-0 text-label text-ink-muted">{formatActivityTime(new Date(option.updated_at), new Date())}</span>
            </MenuItem>
          ))}
          {thread && !isPhone() && (
            <div className="mt-1.5 border-t border-line pt-1.5">
              <MenuItem onSelect={() => setOpenDialog("rename")}>
                <Pencil size={16} aria-hidden="true" /> Rename this conversation
              </MenuItem>
              <MenuItem onSelect={() => setOpenDialog("export")}>
                <Upload size={16} aria-hidden="true" /> Export context
              </MenuItem>
              <MenuItem isDanger onSelect={() => setOpenDialog("delete")}>
                <Trash2 size={16} aria-hidden="true" /> Delete this conversation
              </MenuItem>
            </div>
          )}
        </Menu>
      ) : (
        <span />
      )}
      <div className="flex shrink-0 text-ink-muted">
        <IconAction label="New conversation" Icon={SquarePen} onClick={() => void navigate(buildNewThreadPath(agent.id))} />
        {!isPhone() && <IconAction label={`Edit ${agent.name}`} Icon={Settings2} onClick={() => void navigate(buildEditAgentPath(agent.id))} />}
      </div>
      {openDialog === "rename" && thread && <RenameThreadDialog thread={thread} onClose={() => setOpenDialog(null)} />}
      {openDialog === "export" && thread && <ExportContextDialog thread={thread} onClose={() => setOpenDialog(null)} />}
      {openDialog === "delete" && thread && <DeleteThreadDialog agentId={agent.id} thread={thread} onClose={() => setOpenDialog(null)} />}
    </div>
  );
}

function IconAction({ label, Icon, onClick }: { label: string; Icon: typeof SquarePen; onClick: () => void }) {
  return (
    <button type="button" aria-label={label} title={label} onClick={onClick} className="rounded-field p-2.5 hover:bg-card hover:text-ink">
      <Icon size={18} aria-hidden="true" />
    </button>
  );
}
