import { useState } from "react";
import { ApiError } from "../../api/client";
import { useCreateSchedule, useUpdateSchedule } from "../../api/schedules";
import type { Agent } from "../../domain/agent";
import { DEFAULT_FREQUENCY, parseFrequency, toCron, type Schedule } from "../../domain/schedule";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { Dialog } from "../../shared/ui/Dialog";
import { Select } from "../../shared/ui/Select";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";
import { FrequencyField } from "./FrequencyField";

interface ScheduleDialogProps {
  agents: Agent[];
  /** Sem tarefa, a janela cria uma. */
  schedule?: Schedule;
  onClose: () => void;
}

export function ScheduleDialog({ agents, schedule, onClose }: ScheduleDialogProps) {
  const [agentId, setAgentId] = useState(schedule?.agent_id ?? agents[0]?.id ?? "");
  const [title, setTitle] = useState(schedule?.title ?? "");
  const [prompt, setPrompt] = useState(schedule?.prompt ?? "");
  const [frequency, setFrequency] = useState(schedule ? parseFrequency(schedule.cron) : DEFAULT_FREQUENCY);
  const create = useCreateSchedule();
  const update = useUpdateSchedule(schedule?.id ?? "");
  const { error, isPending } = schedule ? update : create;
  const isTitleError = error instanceof ApiError && error.field === "title";
  const isMissingField = !title.trim() || !prompt.trim() || !frequency.time || (frequency.kind === "weekly" && frequency.days.length === 0);

  function save() {
    const timezone = schedule?.timezone ?? Intl.DateTimeFormat().resolvedOptions().timeZone;
    const fields = { title: title.trim(), prompt: prompt.trim(), cron: toCron(frequency), timezone, enabled: schedule?.enabled ?? true };
    if (schedule) update.mutate(fields, { onSuccess: onClose });
    else create.mutate({ ...fields, agent_id: agentId }, { onSuccess: onClose });
  }

  return (
    <Dialog title={schedule ? "Editar tarefa" : "Nova tarefa"} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save();
        }}
      >
        <TextField label="Nome" value={title} onChange={(event) => setTitle(event.target.value)} error={isTitleError ? error.message : undefined} autoFocus />
        {!schedule && (
          <label className="flex flex-col gap-2 font-medium">
            Quem faz
            <Select value={agentId} onChange={(event) => setAgentId(event.target.value)} className="w-full font-normal">
              {agents.map(({ id, name }) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </Select>
          </label>
        )}
        <TextArea label="O que fazer" value={prompt} onChange={(event) => setPrompt(event.target.value)} placeholder="Escreva como se fosse uma mensagem para o agente." />
        <FrequencyField value={frequency} onChange={setFrequency} />
        <p className="text-[13px] text-ink-muted">Se a tarefa precisar da sua aprovação, ela para e espera por você.</p>
        {error && !isTitleError && <ErrorNotice error={error} />}
        <Button type="submit" className="self-end" disabled={isMissingField || isPending}>
          {schedule ? "Salvar" : "Criar tarefa"}
        </Button>
      </form>
    </Dialog>
  );
}
