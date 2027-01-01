import type { CommunityAgent } from "../../api/community";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { AgentSummary, AgentTexts } from "./CommunityGrid";

interface ShareAgentDialogProps {
  agent: Pick<CommunityAgent, "name" | "role" | "color" | "accessory" | "instructions" | "skills">;
  onClose: () => void;
}

export function ShareAgentDialog({ agent, onClose }: ShareAgentDialogProps) {
  return (
    <ConfirmDialog title={`Share ${agent.name} with the community?`} confirmLabel="Continue on GitHub" isDanger={false} isWorking={false} onConfirm={onClose} onClose={onClose}>
      <AgentSummary agent={agent} detail="Anyone will be able to see and use it" />
      <p className="mt-4">Only what you see here is shared. Memory, conversations, apps and permissions stay on your Mac.</p>
      <AgentTexts agent={agent} />
      <p className="mt-4">GitHub opens with everything filled in, and you send it from your account. The agent appears in Community after a review.</p>
    </ConfirmDialog>
  );
}
