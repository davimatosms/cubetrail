import { useState } from "react";
import { useDecideApproval } from "../../api/useDecideApproval";
import { describeApproval, type Approval, type ApprovalStatus } from "../../domain/approval";
import { describeFileChanges, type FileChange } from "../../domain/fileChange";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { MarkdownText } from "../conversation/MarkdownText";

const OUTCOMES: Record<Exclude<ApprovalStatus, "pending">, { text: string; className: string }> = {
  approved: { text: "You approved", className: "text-success" },
  rejected: { text: "You rejected", className: "text-danger" },
  expired: { text: "Expired without an answer", className: "text-ink-muted" },
};

interface ApprovalCardProps {
  approval: Approval;
  onOpenFiles: (files: FileChange[]) => void;
}

export function ApprovalCard({ approval, onOpenFiles }: ApprovalCardProps) {
  const decide = useDecideApproval();
  const { question, facts, files, plan } = describeApproval(approval);
  const [comment, setComment] = useState("");
  const isPending = approval.status === "pending";
  const isCommand = approval.tool_name === "shell_exec";

  return (
    <section aria-label={question} className="w-full max-w-lg self-start rounded-[20px] border border-line bg-card p-4">
      <h2 className="flex items-baseline gap-2.5 text-[15px] font-semibold wrap-anywhere">
        {isPending && <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-attention" />}
        {question}
      </h2>
      {files.length > 0 && (
        <button type="button" onClick={() => onOpenFiles(files)} className="mt-1 text-[13px] text-ink-muted underline underline-offset-2 hover:text-ink">
          View change: {describeFileChanges(files)}
        </button>
      )}
      {plan !== undefined && (
        <div className="mt-3 max-h-[28rem] overflow-auto rounded-lg bg-canvas px-4 py-3 text-[13px]">
          <MarkdownText text={plan} />
        </div>
      )}
      {facts.length > 0 && (
        <dl className="mt-3 flex flex-col gap-2.5 text-[13px]">
          {facts.map(({ label, value, isCode }) => (
            <div key={label}>
              <dt className="text-ink-muted">{label}</dt>
              <dd className={`mt-0.5 max-h-60 overflow-auto whitespace-pre-wrap wrap-anywhere ${isCode ? "rounded-lg bg-canvas px-3 py-2 font-mono text-xs" : ""}`}>{value}</dd>
            </div>
          ))}
        </dl>
      )}
      {approval.status === "pending" ? (
        <>
          {approval.can_always_allow && (
            <p className="mt-3 text-[13px] text-ink-muted">Always allow covers only this {isCommand ? "command" : "action"}, for this agent. You can undo it in Settings.</p>
          )}
          {plan !== undefined && (
            <textarea
              value={comment}
              onChange={(event) => setComment(event.target.value)}
              maxLength={4000}
              rows={2}
              aria-label="What should change in the plan?"
              placeholder="What should change? (optional)"
              className="mt-3 field-sizing-content max-h-40 w-full resize-none rounded-lg border border-line bg-canvas px-3 py-2 text-[13px] outline-none placeholder:text-ink-muted focus:border-ink-muted"
            />
          )}
          <div className="mt-4 flex flex-wrap gap-3 *:flex-1">
            <Button disabled={decide.isPending} onClick={() => decide.mutate({ approvalId: approval.id, decision: "approved" })}>
              {approval.can_always_allow ? "Allow once" : "Approve"}
            </Button>
            {approval.can_always_allow && (
              <Button variant="secondary" disabled={decide.isPending} onClick={() => decide.mutate({ approvalId: approval.id, decision: "approved", always: true })}>
                Always allow
              </Button>
            )}
            <Button variant="secondary" disabled={decide.isPending} onClick={() => decide.mutate({ approvalId: approval.id, decision: "rejected", comment: comment.trim() || undefined })}>
              {comment.trim() ? "Send changes" : "Reject"}
            </Button>
          </div>
        </>
      ) : (
        <p className={`mt-3 text-[13px] font-medium wrap-anywhere ${OUTCOMES[approval.status].className}`}>{OUTCOMES[approval.status].text}{approval.comment ? `: ${approval.comment}` : ""}</p>
      )}
      {decide.error && (
        <div className="mt-3">
          <ErrorNotice error={decide.error} />
        </div>
      )}
    </section>
  );
}
