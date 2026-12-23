import type { ApprovalDecision, ApprovalItem } from "../../domain/conversation";
import { describeFileChange } from "../../domain/fileChange";
import { Button } from "../../shared/ui/Button";

const DECISION_LABELS: Record<ApprovalDecision, string> = { approved: "Você aprovou", rejected: "Você recusou" };

interface ApprovalCardProps {
  approval: ApprovalItem;
  onDecide: (decision: ApprovalDecision) => void;
  onOpenFileChange: () => void;
}

export function ApprovalCard({ approval, onDecide, onOpenFileChange }: ApprovalCardProps) {
  return (
    <section aria-label={approval.question} className="w-full max-w-96 self-start rounded-[20px] border border-line bg-card p-4">
      <h2 className="flex items-center gap-2.5 text-[15px] font-semibold">
        {approval.status === "pending" && <span aria-hidden="true" className="size-2 rounded-full bg-attention" />}
        {approval.question}
      </h2>
      <button type="button" onClick={onOpenFileChange} className="mt-1 text-[13px] text-ink-muted underline underline-offset-2 hover:text-ink">
        Ver mudança: {describeFileChange(approval.fileChange)}
      </button>
      {approval.status === "pending" ? (
        <div className="mt-4 grid grid-cols-2 gap-3">
          <Button onClick={() => onDecide("approved")}>Aprovar</Button>
          <Button variant="secondary" onClick={() => onDecide("rejected")}>
            Recusar
          </Button>
        </div>
      ) : (
        <p className={`mt-3 font-medium ${approval.status === "approved" ? "text-success" : "text-danger"}`}>{DECISION_LABELS[approval.status]}</p>
      )}
    </section>
  );
}
