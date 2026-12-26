import { Copy, Ellipsis, Eye, EyeOff, Mail, MailOpen, Pin, PinOff } from "lucide-react";
import { useNavigate } from "react-router";
import { useArrangeAgent, useDuplicateAgent } from "../api/team";
import type { Agent } from "../domain/agent";
import { buildAgentPath } from "../routes";
import { Menu, MenuItem } from "../shared/ui/Menu";

interface AgentMenuProps {
  agent: Agent;
  hasThreads: boolean;
  isUnread: boolean;
  onError: (error: Error) => void;
}

export function AgentMenu({ agent, hasThreads, isUnread, onError }: AgentMenuProps) {
  const navigate = useNavigate();
  const arrange = useArrangeAgent();
  const duplicate = useDuplicateAgent();
  const change = (listing: { pinned?: boolean; hidden?: boolean; unread?: boolean }) => arrange.mutate({ agentId: agent.id, ...listing }, { onError });

  return (
    <Menu label={`Options of ${agent.name}`} trigger={<Ellipsis size={18} aria-hidden="true" />} triggerClassName="block rounded-small p-1 hover:text-ink" align="right" listClassName="w-52">
      <MenuItem onSelect={() => change({ pinned: !agent.pinned })}>
        {agent.pinned ? <PinOff size={16} aria-hidden="true" /> : <Pin size={16} aria-hidden="true" />}
        {agent.pinned ? "Unpin" : "Pin"}
      </MenuItem>
      <MenuItem onSelect={() => duplicate.mutate(agent.id, { onSuccess: (copy) => void navigate(buildAgentPath(copy.id)), onError })}>
        <Copy size={16} aria-hidden="true" />
        Duplicate
      </MenuItem>
      {hasThreads && (
        <MenuItem onSelect={() => change({ unread: !isUnread })}>
          {isUnread ? <MailOpen size={16} aria-hidden="true" /> : <Mail size={16} aria-hidden="true" />}
          {isUnread ? "Mark as read" : "Mark as unread"}
        </MenuItem>
      )}
      <MenuItem onSelect={() => change({ hidden: !agent.hidden })}>
        {agent.hidden ? <Eye size={16} aria-hidden="true" /> : <EyeOff size={16} aria-hidden="true" />}
        {agent.hidden ? "Show" : "Hide"}
      </MenuItem>
    </Menu>
  );
}
