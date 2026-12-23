import { Check, Ellipsis, MessageSquare, Pencil, Trash2, X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Link, useNavigate } from "react-router";
import { useDeleteSchedule, useUpdateSchedule } from "../../api/schedules";
import type { Agent } from "../../domain/agent";
import { describeFrequency, type Schedule } from "../../domain/schedule";
import { buildThreadPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Mascot } from "../../shared/mascot/Mascot";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { ConfirmDialog } from "../../shared/ui/ConfirmDialog";
import { Menu, MenuItem } from "../../shared/ui/Menu";
import { Switch } from "../../shared/ui/Switch";
import { ScheduleDialog } from "./ScheduleDialog";

export function ScheduleCard({ schedule, agent }: { schedule: Schedule; agent: Agent }) {
  const navigate = useNavigate();
  const update = useUpdateSchedule(schedule.id);
  const remove = useDeleteSchedule(schedule.id);
  const [openDialog, setOpenDialog] = useState<"edit" | "delete" | null>(null);
  const threadPath = buildThreadPath(agent.id, schedule.thread_id);

  return (
    <li className="rounded-[18px] border border-line bg-card px-5 py-4.5">
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3">
        <div className="flex min-w-0 flex-1 basis-72 items-center gap-4">
          <Mascot agent={agent} size={44} />
          <div className="min-w-0">
            <h3 className="font-medium wrap-anywhere">{schedule.title}</h3>
            <p className="text-[13px] text-ink-muted">
              {agent.name}, {describeFrequency(schedule.cron)}
            </p>
          </div>
        </div>
        <Detail label="Próxima">{schedule.next_run_at ? formatMoment(new Date(schedule.next_run_at), new Date()) : <span className="text-ink-muted">Pausada</span>}</Detail>
        <Detail label="Última vez">
          <LastRun schedule={schedule} threadPath={threadPath} />
        </Detail>
        <div className="flex items-center gap-4">
          <Switch label={`${schedule.title} ativa`} isOn={schedule.enabled} disabled={update.isPending} onChange={(enabled) => update.mutate({ ...schedule, enabled })} />
          <Menu label={`Opções de ${schedule.title}`} align="right" trigger={<Ellipsis size={20} aria-hidden="true" />} triggerClassName="rounded-lg p-2 text-ink-muted hover:text-ink">
            <MenuItem onSelect={() => void navigate(threadPath)}>
              <MessageSquare size={16} aria-hidden="true" /> Abrir conversa
            </MenuItem>
            <MenuItem onSelect={() => setOpenDialog("edit")}>
              <Pencil size={16} aria-hidden="true" /> Editar
            </MenuItem>
            <MenuItem isDanger onSelect={() => setOpenDialog("delete")}>
              <Trash2 size={16} aria-hidden="true" /> Apagar
            </MenuItem>
          </Menu>
        </div>
      </div>
      {update.error && (
        <div className="mt-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
      {openDialog === "edit" && <ScheduleDialog agents={[agent]} schedule={schedule} onClose={() => setOpenDialog(null)} />}
      {openDialog === "delete" && (
        <ConfirmDialog title={`Apagar ${schedule.title}?`} confirmLabel="Apagar" isWorking={remove.isPending} error={remove.error} onConfirm={() => remove.mutate(undefined)} onClose={() => setOpenDialog(null)}>
          A tarefa não roda mais. A conversa com as respostas dela continua guardada.
        </ConfirmDialog>
      )}
    </li>
  );
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="w-44">
      <p className="text-[13px] text-ink-muted">{label}</p>
      <div className="mt-0.5">{children}</div>
    </div>
  );
}

function LastRun({ schedule: { last_run: run }, threadPath }: { schedule: Schedule; threadPath: string }) {
  if (!run) return <span className="text-ink-muted">Ainda não rodou</span>;
  if (run.status === "running") return "Rodando agora";
  if (run.status === "waiting_approval") {
    return (
      <Link to={threadPath} className="text-attention hover:underline">
        <span aria-hidden="true" className="mr-2 inline-block size-2 rounded-full bg-attention" />
        Esperando sua resposta
      </Link>
    );
  }
  const isDone = run.status === "done";
  const Icon = isDone ? Check : X;
  return (
    <span title={run.error} className="flex items-center gap-1.5">
      <Icon size={16} aria-label={isDone ? "Deu certo" : run.status === "failed" ? "Falhou" : "Interrompida"} className={`shrink-0 ${isDone ? "text-success" : "text-danger"}`} />
      {formatMoment(new Date(run.started_at), new Date())}
    </span>
  );
}
