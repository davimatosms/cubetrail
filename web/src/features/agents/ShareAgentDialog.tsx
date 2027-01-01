import { useSharePreview } from "../../api/community";
import type { Agent } from "../../domain/agent";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Dialog } from "../../shared/ui/Dialog";
import { AgentSummary, AgentTexts } from "./CommunityGrid";

/** Mostra o agente salvo, e não o que ainda está sendo editado. Nada é enviado por aqui. */
export function ShareAgentDialog({ agent, onClose }: { agent: Agent; onClose: () => void }) {
  const preview = useSharePreview(agent.id);
  if (!preview.data) {
    return (
      <Dialog title={`Share ${agent.name} with the community?`} onClose={onClose}>
        {preview.error ? <ErrorNotice error={preview.error} /> : <p role="status" className="text-ink-muted">Preparing…</p>}
      </Dialog>
    );
  }

  const { agent: shared, has_secret: hasSecret, submission } = preview.data;
  async function openGitHub() {
    // Se a cópia falhar, a pessoa ainda tem o texto no botão de exportar.
    if (submission.text) await navigator.clipboard.writeText(submission.text).catch(() => undefined);
    window.open(submission.url, "_blank", "noopener");
    onClose();
  }

  return (
    <ConfirmDialog title={`Share ${shared.name} with the community?`} confirmLabel={submission.text ? "Copy and continue on GitHub" : "Continue on GitHub"} isDanger={false} isWorking={false} onConfirm={() => void openGitHub()} onClose={onClose}>
      <AgentSummary agent={shared} detail="Anyone will be able to see and use it" />
      {hasSecret && (
        <p role="alert" className="mt-4 text-attention">
          Something here looks like a password or a key. Remove it before you continue.
        </p>
      )}
      <p className="mt-4">Only what you see here is shared. Memory, conversations, apps and permissions stay on your Mac.</p>
      <AgentTexts agent={shared} />
      <p className="mt-4">
        {submission.text ? "This agent is long, so it is copied for you to paste on GitHub." : "GitHub opens with everything filled in, and you send it from your account."} Your GitHub username appears as the author after a review.
      </p>
    </ConfirmDialog>
  );
}
