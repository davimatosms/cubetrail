import { useState } from "react";
import { ApiError } from "../../api/client";
import { useCreateSchedule, useUpdateSchedule } from "../../api/schedules";
import type { Agent } from "../../domain/agent";
import { CHECK_INTERVALS, DEFAULT_FREQUENCY, MAIN_AGENT_DRAFT, parseFrequency, toCron, type Schedule } from "../../domain/schedule";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { Select } from "../../shared/ui/Select";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";
import { AppCheckField } from "./AppCheckField";
import { buildAppTrigger, EMPTY_APP_CHECK, parseAppCheck } from "./appCheck";
import { FrequencyField } from "./FrequencyField";

type StartKind = "time" | "project" | "app";

interface ScheduleDialogProps {
  agents: Agent[];
  /** Sem tarefa, a janela cria uma. */
  schedule?: Schedule;
  /** Cria o agente principal, que só lê e sugere. */
  isMainAgent?: boolean;
  onClose: () => void;
}

export function ScheduleDialog({ agents, schedule, isMainAgent = Boolean(schedule?.suggest_tokens), onClose }: ScheduleDialogProps) {
  const draft = schedule ?? (isMainAgent ? MAIN_AGENT_DRAFT : undefined);
  const [agentId, setAgentId] = useState(schedule?.agent_id ?? agents[0]?.id ?? "");
  const [title, setTitle] = useState(draft?.title ?? "");
  const [prompt, setPrompt] = useState(draft?.prompt ?? "");
  const [frequency, setFrequency] = useState(schedule && !schedule.trigger ? parseFrequency(schedule.cron) : DEFAULT_FREQUENCY);
  const [tokenLimit, setTokenLimit] = useState(String(draft?.suggest_tokens ?? 0));
  const [start, setStart] = useState<StartKind>(schedule?.trigger?.kind ?? "time");
  const [interval, setInterval] = useState(schedule?.trigger ? schedule.cron : "*/10 * * * *");
  const [appCheck, setAppCheck] = useState(schedule?.trigger?.kind === "app" ? parseAppCheck(schedule.trigger) : EMPTY_APP_CHECK);
  const appTrigger = buildAppTrigger(appCheck);
  const create = useCreateSchedule();
  const update = useUpdateSchedule(schedule?.id ?? "");
  const { error, isPending } = schedule ? update : create;
  const isTitleError = error instanceof ApiError && error.field === "title";
  const isTokenError = error instanceof ApiError && error.field === "suggest_tokens";
  const isMissingField = !title.trim() || !prompt.trim() || (start === "time" && (!frequency.time || (frequency.kind === "weekly" && frequency.days.length === 0))) || (start === "app" && !appTrigger);

  function save() {
    const timezone = schedule?.timezone ?? Intl.DateTimeFormat().resolvedOptions().timeZone;
    const trigger = { time: null, project: { kind: "project" as const }, app: appTrigger }[start];
    const fields = { title: title.trim(), prompt: prompt.trim(), suggest_tokens: isMainAgent ? Number(tokenLimit) : 0, cron: start === "time" ? toCron(frequency) : interval, trigger, timezone, enabled: schedule?.enabled ?? true };
    if (schedule) update.mutate(fields, { onSuccess: onClose });
    else create.mutate({ ...fields, agent_id: agentId }, { onSuccess: onClose });
  }

  return (
    <Dialog title={isMainAgent ? "Main agent" : schedule ? "Edit task" : "New task"} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save();
        }}
      >
        <TextField label="Name" value={title} onChange={(event) => setTitle(event.target.value)} error={isTitleError ? error.message : undefined} autoFocus />
        {!schedule && (
          <label className="flex flex-col gap-2 font-medium">
            Who does it
            <Select value={agentId} onChange={(event) => setAgentId(event.target.value)} className="w-full font-normal">
              {agents.map(({ id, name }) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </Select>
          </label>
        )}
        <TextArea label="What to do" value={prompt} onChange={(event) => setPrompt(event.target.value)} placeholder="Write it as a message to the agent." />
        <label className="flex flex-col gap-2 font-medium">
          When it starts
          <Select value={start} onChange={(event) => setStart(event.target.value as StartKind)} className="w-full font-normal">
            <option value="time">At certain times</option>
            <option value="project">When the project changes</option>
            <option value="app">When an app has news</option>
          </Select>
        </label>
        {start === "time" && <FrequencyField value={frequency} onChange={setFrequency} />}
        {start === "app" && <AppCheckField agentId={agentId} value={appCheck} onChange={setAppCheck} />}
        {start !== "time" && (
          <>
            <label className="flex flex-col gap-2 font-medium">
              Check
              <Select value={interval} onChange={(event) => setInterval(event.target.value)} className="w-full font-normal">
                {!(interval in CHECK_INTERVALS) && <option value={interval}>Custom ({interval})</option>}
                {Object.entries(CHECK_INTERVALS).map(([cron, label]) => (
                  <option key={cron} value={cron}>
                    {label}
                  </option>
                ))}
              </Select>
            </label>
            <p className="text-[13px] text-ink-muted">Checking uses no AI. The task starts only when something changed, up to 3 times an hour.</p>
          </>
        )}
        {isMainAgent && (
          <TextField
            label="Token limit each time"
            type="number"
            min={1000}
            max={10_000_000}
            required
            value={tokenLimit}
            onChange={(event) => setTokenLimit(event.target.value)}
            error={isTokenError ? error.message : undefined}
          />
        )}
        <p className="text-[13px] text-ink-muted">
          {isMainAgent ? "It only reads. To act on a suggestion, answer it in its conversation." : "If the task needs your approval, it stops and waits for you."}
        </p>
        {error && !isTitleError && !isTokenError && <ErrorNotice error={error} />}
        <Button type="submit" className="self-end" disabled={isMissingField || isPending}>
          {schedule ? "Save" : isMainAgent ? "Turn on" : "Create task"}
        </Button>
      </form>
    </Dialog>
  );
}
