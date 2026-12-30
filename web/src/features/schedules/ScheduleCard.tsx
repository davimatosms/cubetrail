import { Check, Ellipsis, MessageSquare, Pencil, Play, Trash2, X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { useConnections } from "../../api/connections";
import { useDeleteSchedule, useTestSchedule, useUpdateSchedule } from "../../api/schedules";
import type { Agent } from "../../domain/agent";
import { describeStart, isRunning, type Schedule } from "../../domain/schedule";
import { buildThreadPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Menu, MenuItem } from "../../shared/ui/Menu";
import { Switch } from "../../shared/ui/Switch";
import { ScheduleDialog } from "./ScheduleDialog";

export function ScheduleCard({ schedule, agent }: { schedule: Schedule; agent: Agent }) {
  const navigate = useNavigate();
  const { data: connections = [] } = useConnections();
  const update = useUpdateSchedule(schedule.id);
  const remove = useDeleteSchedule(schedule.id);
  const test = useTestSchedule(schedule.id);
  const error = update.error ?? test.error;
  const [openDialog, setOpenDialog] = useState<"edit" | "delete" | null>(null);
  const isMainAgent = Boolean(schedule.suggest_tokens);
  const threadPath = buildThreadPath(agent.id, schedule.thread_id);

  return (
    <li className="rounded-card border border-line bg-card px-5 py-4.5">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
        <div className="flex min-w-0 flex-1 basis-72 items-center gap-4">
          <AgentAvatar agent={agent} size={44} />
          <div className="min-w-0">
            <h3 className="font-medium wrap-anywhere">{schedule.title}</h3>
            <p className="text-detail text-ink-muted">
              {agent.name}, {describeStart(schedule, connections)}
            </p>
            {isMainAgent && <p className="text-detail text-ink-muted">Only suggests, up to {schedule.suggest_tokens?.toLocaleString("en-US")} tokens each time</p>}
          </div>
        </div>
        <Detail label={schedule.trigger ? "Next check" : "Next"}>{schedule.next_run_at ? formatMoment(new Date(schedule.next_run_at), new Date()) : <span className="text-ink-muted">Paused</span>}</Detail>
        <Detail label="Last run">
          <LastRun schedule={schedule} threadPath={threadPath} />
        </Detail>
        <div className="flex items-center gap-4">
          <Switch label={`${schedule.title} active`} isOn={schedule.enabled} disabled={update.isPending} onChange={(enabled) => update.mutate({ ...schedule, enabled })} />
          <Menu label={`Options for ${schedule.title}`} align="right" trigger={<Ellipsis size={20} aria-hidden="true" />} triggerClassName="rounded-small p-2 text-ink-muted hover:text-ink">
            {!isRunning(schedule) && (
              <MenuItem onSelect={() => test.mutate(undefined)}>
                <Play size={16} aria-hidden="true" /> Test now
              </MenuItem>
            )}
            <MenuItem onSelect={() => void navigate(threadPath)}>
              <MessageSquare size={16} aria-hidden="true" /> Open conversation
            </MenuItem>
            <MenuItem onSelect={() => setOpenDialog("edit")}>
              <Pencil size={16} aria-hidden="true" /> Edit
            </MenuItem>
            <MenuItem isDanger onSelect={() => setOpenDialog("delete")}>
              <Trash2 size={16} aria-hidden="true" /> Delete
            </MenuItem>
          </Menu>
        </div>
      </div>
      {schedule.trigger_error && <p className="mt-3 text-detail text-attention">The last check failed: {schedule.trigger_error}</p>}
      {error && (
        <div className="mt-3">
          <ErrorNotice error={error} />
        </div>
      )}
      {openDialog === "edit" && <ScheduleDialog agents={[agent]} schedule={schedule} onClose={() => setOpenDialog(null)} />}
      {openDialog === "delete" && (
        <ConfirmDialog title={`Delete ${schedule.title}?`} confirmLabel="Delete" isWorking={remove.isPending} error={remove.error} onConfirm={() => remove.mutate(undefined)} onClose={() => setOpenDialog(null)}>
          The task will not run again. The conversation with its answers is kept.
        </ConfirmDialog>
      )}
    </li>
  );
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="w-44">
      <p className="text-detail text-ink-muted">{label}</p>
      <div className="mt-0.5">{children}</div>
    </div>
  );
}

function LastRun({ schedule: { last_run: run }, threadPath }: { schedule: Schedule; threadPath: string }) {
  if (!run) return <span className="text-ink-muted">Has not run yet</span>;
  if (run.status === "running") return "Running now";
  if (run.status === "waiting_approval") {
    return (
      <Link to={threadPath} className="text-attention hover:underline">
        <span aria-hidden="true" className="mr-2 inline-block size-2 rounded-full bg-attention" />
        Waiting for your answer
      </Link>
    );
  }
  const isDone = run.status === "done";
  const Icon = isDone ? Check : X;
  return (
    <span title={run.error} className="flex items-center gap-1.5">
      <Icon size={16} aria-label={isDone ? "Succeeded" : run.status === "failed" ? "Failed" : "Interrupted"} className={`shrink-0 ${isDone ? "text-success" : "text-danger"}`} />
      {formatMoment(new Date(run.started_at), new Date())}
    </span>
  );
}
