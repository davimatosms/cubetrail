import { Check, Puzzle } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Link } from "react-router";
import { ApiError } from "../../api/client";
import type { Agent, WorkspaceMode } from "../../domain/agent";
import type { Connection } from "../../domain/connection";
import { ROUTES } from "../../routes";
import { AppIcon } from "../../shared/apps/AppIcon";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { ModelSelect } from "../../shared/ui/ModelSelect";
import { Select } from "../../shared/ui/Select";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";
import type { AgentDraft } from "./agentDraft";
import { AppearancePanel } from "./AppearancePanel";
import { PermissionsField } from "./PermissionsField";
import { useSaveAgent } from "./useSaveAgent";

const WORKSPACE_LABELS: Record<WorkspaceMode, string> = {
  shared: "Direto na pasta do projeto",
  worktree: "Em uma cópia isolada, com branch própria (precisa de Git)",
  none: "Sem acesso ao projeto",
};

/** Campos que já mostram o próprio erro. Os outros aparecem no fim do formulário. */
const FIELDS_WITH_ERROR = ["name", "role", "model"];

interface AgentFormProps {
  title: string;
  submitLabel: string;
  initial: AgentDraft;
  connections: Connection[];
  agentId?: string;
  onSaved: (agent: Agent) => void;
  onCancel: () => void;
  extraAction?: ReactNode;
}

export function AgentForm({ title, submitLabel, initial, connections, agentId, onSaved, onCancel, extraAction }: AgentFormProps) {
  const [draft, setDraft] = useState(initial);
  const save = useSaveAgent(initial, connections, agentId);
  const change = (changes: Partial<AgentDraft>) => setDraft((current) => ({ ...current, ...changes }));
  const failedField = save.error instanceof ApiError ? save.error.field : undefined;
  const errorOf = (field: string) => (failedField === field ? save.error?.message : undefined);

  function toggleConnection(id: string) {
    const isAllowed = draft.connectionIds.includes(id);
    change({ connectionIds: isAllowed ? draft.connectionIds.filter((other) => other !== id) : [...draft.connectionIds, id] });
  }

  return (
    <div className="flex min-w-0 flex-1 gap-1 max-xl:flex-col max-xl:overflow-y-auto">
      <main className="min-w-0 flex-1 overflow-y-auto rounded-2xl bg-panel px-12 py-9 max-xl:overflow-visible max-lg:px-5">
        <h1 className="text-[26px] leading-tight font-semibold">{title}</h1>
        <form
          noValidate
          className="mt-7 flex flex-col gap-6"
          onSubmit={(event) => {
            event.preventDefault();
            save.mutate(draft, { onSuccess: onSaved });
          }}
        >
          <div className="grid gap-4 md:grid-cols-2">
            <TextField label="Nome" value={draft.name} onChange={(event) => change({ name: event.target.value })} error={errorOf("name")} />
            <TextField label="Função" value={draft.role} onChange={(event) => change({ role: event.target.value })} error={errorOf("role")} />
          </div>
          <TextArea
            label="Instruções"
            hint="Salvas no SOUL.md do agente"
            value={draft.instructions}
            onChange={(event) => change({ instructions: event.target.value })}
            placeholder="Como este agente deve trabalhar e responder?"
          />
          <div>
            <h2 className="font-medium">Modelo</h2>
            <ModelSelect
              label="Modelo"
              emptyLabel="Usar o modelo padrão"
              value={{ provider: draft.provider, model: draft.model }}
              onChange={({ provider, model }) => change({ provider, model })}
              className="mt-2 w-full"
            />
            {errorOf("model") && <p className="mt-1.5 text-[13px] text-danger">{errorOf("model")}</p>}
          </div>
          <fieldset>
            <legend className="font-medium">Apps que pode usar</legend>
            <div className="mt-2 flex flex-wrap gap-3">
              {connections.map(({ id, name }) => (
                <label key={id} className="flex h-12 cursor-pointer items-center gap-2.5 rounded-2xl border border-line bg-card px-4 has-checked:border-ink has-focus-visible:outline-2 has-focus-visible:outline-ink">
                  <input type="checkbox" checked={draft.connectionIds.includes(id)} onChange={() => toggleConnection(id)} className="peer sr-only" />
                  <AppIcon name={name} size={28} />
                  {name}
                  <Check size={16} aria-hidden="true" className="hidden peer-checked:block" />
                </label>
              ))}
              <Link to={ROUTES.plugins} className="flex h-12 items-center gap-2.5 rounded-2xl border border-dashed border-line px-4 text-ink-muted hover:text-ink">
                <Puzzle size={16} aria-hidden="true" />
                {connections.length > 0 ? "Conectar outro" : "Conectar um app"}
              </Link>
            </div>
          </fieldset>
          <PermissionsField permissions={draft.permissions} onChange={(permissions) => change({ permissions })} />
          <details>
            <summary className="cursor-pointer rounded-md font-medium">Avançado</summary>
            <div className="mt-4 flex flex-col gap-5">
              <TextField label="Passos por turno" type="number" min={1} max={100} value={draft.max_steps || ""} onChange={(event) => change({ max_steps: Number(event.target.value) })} error={errorOf("max_steps")} className="max-w-52" />
              <label className="flex flex-col gap-2 font-medium">
                Onde trabalha
                <Select value={draft.workspace_mode} onChange={(event) => change({ workspace_mode: event.target.value as WorkspaceMode })} className="w-full font-normal">
                  {Object.entries(WORKSPACE_LABELS).map(([mode, label]) => (
                    <option key={mode} value={mode}>
                      {label}
                    </option>
                  ))}
                </Select>
              </label>
              {agentId && <TextArea label="Memória" hint="O que o agente guardou para lembrar depois" value={draft.memory} onChange={(event) => change({ memory: event.target.value })} />}
            </div>
          </details>
          {save.error && !FIELDS_WITH_ERROR.includes(failedField ?? "") && <ErrorNotice error={save.error} />}
          <div className="flex flex-wrap items-center gap-3">
            {extraAction}
            <span className="flex-1" />
            <Button variant="secondary" onClick={onCancel}>
              Cancelar
            </Button>
            <Button type="submit" disabled={save.isPending}>
              {submitLabel}
            </Button>
          </div>
        </form>
      </main>
      <AppearancePanel draft={draft} onChange={change} />
    </div>
  );
}
