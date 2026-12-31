import { useRef, useState } from "react";
import { Link } from "react-router";
import { useThreads } from "../../api/conversations";
import { useProjects } from "../../api/projects";
import { useSchedules, useTestSchedule } from "../../api/schedules";
import { useDecideApproval } from "../../api/useDecideApproval";
import { describeApproval, type Approval, type ApprovalDecision, type ApprovalStatus } from "../../domain/approval";
import { describeFileChanges, type FileChange, revealHiddenCharacters } from "../../domain/fileChange";
import { isPhone } from "../../domain/phone";
import { findProjectName } from "../../domain/project";
import { isRunning } from "../../domain/schedule";
import { buildThreadPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { SHORTCUTS } from "../../shared/shortcuts";
import { Button } from "../../shared/ui/Button";
import { TextArea } from "../../shared/ui/TextArea";
import { MarkdownText } from "../conversation/MarkdownText";
import "./approval.css";
import { useDecisionShortcuts } from "./useDecisionShortcuts";

const OUTCOMES: Record<Exclude<ApprovalStatus, "pending">, { text: string; className: string }> = {
  approved: { text: "You approved", className: "text-success" },
  rejected: { text: "You rejected", className: "text-danger" },
  expired: { text: "Expired without an answer", className: "text-ink-muted" },
};

const QUESTION_OUTCOMES = { approved: "Answered", rejected: "Skipped", expired: "Expired without an answer" };

interface ApprovalCardProps {
  approval: Approval;
  onOpenFiles: (files: FileChange[]) => void;
  /** Só um cartão por tela pode ouvir o teclado. */
  hasShortcuts?: boolean;
}

export function ApprovalCard({ approval, onOpenFiles, hasShortcuts = false }: ApprovalCardProps) {
  const decide = useDecideApproval();
  const { question, facts, files, draft, editable = {}, options, scheduleId } = describeApproval(approval);
  const [comment, setComment] = useState("");
  const [isEditing, setIsEditing] = useState(false);
  const isPending = approval.status === "pending";
  const canAlwaysAllow = approval.can_always_allow && !isPhone();
  const canEdit = isPending && Object.keys(editable).length > 0;
  const thread = useThreads().data?.find(({ id }) => id === approval.thread_id);
  const project = useProjects().data?.find(({ id }) => id === thread?.project_id);
  const projectName = project && findProjectName(project);
  const isCommand = approval.tool_name === "shell_exec";
  const answer = (decision: Omit<Parameters<typeof decide.mutate>[0], "approvalId">) => {
    keepFocus();
    decide.mutate({ approvalId: approval.id, ...decision });
  };
  const approve = () => answer({ decision: "approved" });
  const reject = () => answer({ decision: "rejected", comment: comment.trim() || undefined });
  const showsShortcuts = hasShortcuts && isPending && !options && !isEditing;
  const cardRef = useRef<HTMLElement>(null);
  /** O botão usado some com a resposta, e o foco se perderia. */
  function keepFocus() {
    if (cardRef.current?.contains(document.activeElement)) cardRef.current.focus();
  }
  useDecisionShortcuts(cardRef, showsShortcuts && !decide.isPending, (decision) => (decision === "approved" ? approve() : reject()));

  return (
    <section ref={cardRef} tabIndex={-1} aria-label={question} data-status={approval.status} data-answered={decide.isSuccess || undefined} className="approval-card w-full max-w-lg min-w-0 self-start rounded-panel border bg-card p-4">
      <h2 className="flex items-baseline gap-2.5 text-title font-semibold wrap-anywhere">
        {isPending && <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-attention" />}
        {question}
      </h2>
      {approval.concern && <p className="mt-2 text-detail text-attention wrap-anywhere">{revealHiddenCharacters(approval.concern)}</p>}
      {files.length > 0 && (
        <button type="button" onClick={() => onOpenFiles(files)} className="mt-1 text-detail text-ink-muted underline underline-offset-2 hover:text-ink">
          View change: {describeFileChanges(files)}
        </button>
      )}
      {draft !== undefined && (
        <div className="mt-3 max-h-[28rem] overflow-auto rounded-small bg-canvas px-4 py-3 text-detail">
          <MarkdownText text={draft} />
        </div>
      )}
      {facts.length > 0 && !(canEdit && isEditing) && (
        <dl className="mt-3 flex flex-col gap-2.5 text-detail">
          {facts.map(({ label, value, isCode }) => (
            <div key={label}>
              <dt className="text-ink-muted">{label}</dt>
              <dd className={`mt-0.5 max-h-60 overflow-auto whitespace-pre-wrap wrap-anywhere ${isCode ? "rounded-small bg-canvas px-3 py-2 font-mono text-label" : ""}`}>{value}</dd>
            </div>
          ))}
        </dl>
      )}
      {canEdit && isEditing ? (
        <EditForm
          texts={editable}
          isWorking={decide.isPending}
          onApprove={(edits) => answer({ decision: "approved", edits })}
          onCancel={() => {
            keepFocus();
            setIsEditing(false);
          }}
        />
      ) : approval.status === "pending" && options ? (
        <QuestionForm options={options} isWorking={decide.isPending} onAnswer={answer} />
      ) : approval.status === "pending" ? (
        <>
          {canAlwaysAllow && (
            <p className="mt-3 text-detail text-ink-muted">Always allow covers only {approval.tool_name === "web_search" ? "web searches" : `this ${approval.tool_name === "web_read" || approval.tool_name === "browser_open" ? "site" : isCommand ? "command" : "action"}`}, for this agent{projectName && `, in ${projectName}`}. You can undo it in Settings.</p>
          )}
          {draft !== undefined && (
            <textarea
              value={comment}
              onChange={(event) => setComment(event.target.value)}
              maxLength={4000}
              rows={2}
              aria-label="What should change?"
              placeholder="What should change? (optional)"
              className="mt-3 field-sizing-content max-h-40 w-full resize-none rounded-small border border-line bg-canvas px-3 py-2 text-detail outline-none placeholder:text-ink-muted focus:border-ink-muted"
            />
          )}
          <div className="mt-4 flex flex-wrap gap-3 *:flex-1">
            <Button disabled={decide.isPending} onClick={approve} aria-keyshortcuts={showsShortcuts ? "Meta+Enter" : undefined}>
              {approval.can_always_allow ? "Allow once" : "Approve"}
              {showsShortcuts && <KeyHint keys={SHORTCUTS.approve} />}
            </Button>
            {canAlwaysAllow && (
              <Button variant="secondary" disabled={decide.isPending} onClick={() => answer({ decision: "approved", always: true })}>
                {projectName ? `Always allow in ${projectName}` : "Always allow"}
              </Button>
            )}
            <Button variant="secondary" disabled={decide.isPending} onClick={reject} aria-keyshortcuts={showsShortcuts ? "Meta+Backspace" : undefined}>
              {comment.trim() ? "Send changes" : "Reject"}
              {showsShortcuts && <KeyHint keys={SHORTCUTS.reject} />}
            </Button>
            {canEdit && (
              <Button variant="secondary" disabled={decide.isPending} onClick={() => setIsEditing(true)}>
                Edit
              </Button>
            )}
          </div>
        </>
      ) : (
        <p className={`mt-3 text-detail font-medium wrap-anywhere ${OUTCOMES[approval.status].className}`}>{options ? QUESTION_OUTCOMES[approval.status] : OUTCOMES[approval.status].text}{approval.comment ? `: ${approval.comment}` : ""}</p>
      )}
      {scheduleId && approval.status === "approved" && <TestScheduleButton scheduleId={scheduleId} />}
      {decide.error && (
        <div className="mt-3">
          <ErrorNotice error={decide.error} />
        </div>
      )}
    </section>
  );
}

function KeyHint({ keys }: { keys: string }) {
  return (
    <span aria-hidden="true" className="ml-2.5 text-label font-medium opacity-70">
      {keys}
    </span>
  );
}

function TestScheduleButton({ scheduleId }: { scheduleId: string }) {
  const { data: schedules } = useSchedules();
  const test = useTestSchedule(scheduleId);
  const schedule = schedules?.find(({ id }) => id === scheduleId);
  if (!schedule) return null; // Ainda não foi criada, ou a pessoa já a apagou.

  return (
    <div className="mt-3 flex flex-col gap-3">
      <div className="flex flex-wrap items-center gap-4">
        <Button variant="secondary" disabled={test.isPending || isRunning(schedule)} onClick={() => test.mutate(undefined)}>
          {isRunning(schedule) ? "Running" : "Test now"}
        </Button>
        <Link to={buildThreadPath(schedule.agent_id, schedule.thread_id)} className="text-detail text-ink-muted underline underline-offset-2 hover:text-ink">
          Open its conversation
        </Link>
      </div>
      {test.error && <ErrorNotice error={test.error} />}
    </div>
  );
}

interface EditFormProps {
  texts: Record<string, string>;
  isWorking: boolean;
  /** Recebe só o que mudou, ou nada. */
  onApprove: (edits: Record<string, string> | undefined) => void;
  onCancel: () => void;
}

function EditForm({ texts, isWorking, onApprove, onCancel }: EditFormProps) {
  const [edited, setEdited] = useState(texts);
  const changes = Object.entries(edited).filter(([name, text]) => text !== texts[name]);
  return (
    <form
      className="mt-3 flex flex-col gap-4 text-detail"
      onSubmit={(event) => {
        event.preventDefault();
        onApprove(changes.length > 0 ? Object.fromEntries(changes) : undefined);
      }}
    >
      {Object.entries(edited).map(([name, text], index) => (
        <TextArea key={name} autoFocus={index === 0} label={name} value={text} rows={1} isCompact onChange={(event) => setEdited({ ...edited, [name]: event.target.value })} />
      ))}
      <div className="flex gap-3 *:flex-1">
        <Button type="submit" disabled={isWorking}>
          {changes.length > 0 ? "Approve with changes" : "Approve"}
        </Button>
        <Button variant="secondary" disabled={isWorking} onClick={onCancel}>
          Cancel
        </Button>
      </div>
    </form>
  );
}

interface QuestionFormProps {
  options: string[];
  isWorking: boolean;
  onAnswer: (answer: { decision: ApprovalDecision; comment?: string }) => void;
}

function QuestionForm({ options, isWorking, onAnswer }: QuestionFormProps) {
  const [text, setText] = useState("");
  const answer = text.trim();

  return (
    <div className="mt-4 flex flex-col gap-2">
      {options.map((option) => (
        <Button key={option} variant="secondary" disabled={isWorking} onClick={() => onAnswer({ decision: "approved", comment: option })} className="h-auto min-h-10 py-2 text-left wrap-anywhere whitespace-normal">
          {option}
        </Button>
      ))}
      <form
        className="mt-1 flex gap-2"
        onSubmit={(event) => {
          event.preventDefault();
          if (answer) onAnswer({ decision: "approved", comment: answer });
        }}
      >
        <input
          value={text}
          onChange={(event) => setText(event.target.value)}
          maxLength={4000}
          aria-label="Another answer"
          placeholder="Another answer"
          className="min-w-0 flex-1 rounded-small border border-line bg-canvas px-3 py-2 text-detail outline-none placeholder:text-ink-muted focus:border-ink-muted"
        />
        {answer ? (
          <Button type="submit" disabled={isWorking}>
            Send
          </Button>
        ) : (
          <Button variant="secondary" disabled={isWorking} onClick={() => onAnswer({ decision: "rejected" })}>
            Skip
          </Button>
        )}
      </form>
    </div>
  );
}
