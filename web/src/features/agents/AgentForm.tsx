import { Check, Puzzle } from "lucide-react";
import { useState, type ReactNode } from "react";
import { Link } from "react-router";
import type { AgentTemplate } from "../../api/agentTemplates";
import { ApiError } from "../../api/client";
import type { Agent, WorkspaceMode } from "../../domain/agent";
import type { Connection } from "../../domain/connection";
import type { Skill } from "../../domain/skill";
import { ROUTES } from "../../routes";
import { AppIcon } from "../../shared/apps/AppIcon";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { ModelSelect } from "../../shared/ui/ModelSelect";
import { Select } from "../../shared/ui/Select";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";
import { applyTemplate, type AgentDraft } from "./agentDraft";
import { AppearancePanel } from "./AppearancePanel";
import { PermissionsField } from "./PermissionsField";
import { useSaveAgent } from "./useSaveAgent";

const WORKSPACE_LABELS: Record<WorkspaceMode, string> = {
  shared: "Directly in the project folder",
  worktree: "In an isolated copy, on its own branch (needs Git)",
  none: "No access to the project",
};

/** Campos que já mostram o próprio erro. Os outros aparecem no fim do formulário. */
const FIELDS_WITH_ERROR = ["name", "role", "model"];

interface AgentFormProps {
  title: string;
  submitLabel: string;
  initial: AgentDraft;
  /** Preenche o formulário sem contar como já salvo. */
  template?: AgentTemplate | null;
  connections: Connection[];
  skills: Skill[];
  agentId?: string;
  onSaved: (agent: Agent) => void;
  onCancel: () => void;
  extraAction?: ReactNode;
}

export function AgentForm({ title, submitLabel, initial, template = null, connections, skills, agentId, onSaved, onCancel, extraAction }: AgentFormProps) {
  const [draft, setDraft] = useState(() => applyTemplate(initial, template));
  const save = useSaveAgent(initial, connections, skills, agentId);
  const change = (changes: Partial<AgentDraft>) => setDraft((current) => ({ ...current, ...changes }));
  const failedField = save.error instanceof ApiError ? save.error.field : undefined;
  const errorOf = (field: string) => (failedField === field ? save.error?.message : undefined);

  function toggleConnection(id: string) {
    const isAllowed = draft.connectionIds.includes(id);
    change({ connectionIds: isAllowed ? draft.connectionIds.filter((other) => other !== id) : [...draft.connectionIds, id] });
  }

  function toggleSkill(name: string) {
    const isAllowed = draft.skillNames.includes(name);
    change({ skillNames: isAllowed ? draft.skillNames.filter((other) => other !== name) : [...draft.skillNames, name] });
  }

  return (
    <div className="flex min-w-0 flex-1 gap-1 max-xl:flex-col max-xl:overflow-y-auto">
      <main className="min-w-0 flex-1 overflow-y-auto rounded-panel bg-panel px-12 py-9 max-xl:overflow-visible max-lg:px-5">
        <h1 className="text-page font-semibold">{title}</h1>
        <form
          noValidate
          className="mt-7 flex flex-col gap-6"
          onSubmit={(event) => {
            event.preventDefault();
            save.mutate(draft, { onSuccess: onSaved });
          }}
        >
          <div className="grid gap-4 md:grid-cols-2">
            <TextField label="Name" value={draft.name} onChange={(event) => change({ name: event.target.value })} error={errorOf("name")} />
            <TextField label="Role" value={draft.role} onChange={(event) => change({ role: event.target.value })} error={errorOf("role")} />
          </div>
          <TextArea
            label="Instructions"
            hint="Saved in the agent's SOUL.md"
            value={draft.instructions}
            onChange={(event) => change({ instructions: event.target.value })}
            placeholder="How should this agent work and answer?"
          />
          <div>
            <h2 className="font-medium">Model</h2>
            <ModelSelect
              label="Model"
              emptyLabel="Use the default model"
              value={{ provider: draft.provider, model: draft.model }}
              onChange={({ provider, model }) => change({ provider, model })}
              className="mt-2 w-full"
            />
            {errorOf("model") && <p className="mt-1.5 text-detail text-danger">{errorOf("model")}</p>}
          </div>
          <fieldset>
            <legend className="font-medium">Apps it can use</legend>
            <div className="mt-2 flex flex-wrap gap-3">
              {connections.map(({ id, name }) => (
                <label key={id} className="flex h-12 cursor-pointer items-center gap-2.5 rounded-card border border-line bg-card px-4 has-checked:border-ink has-focus-visible:outline-2 has-focus-visible:outline-focus">
                  <input type="checkbox" checked={draft.connectionIds.includes(id)} onChange={() => toggleConnection(id)} className="peer sr-only" />
                  <AppIcon name={name} size={28} />
                  {name}
                  <Check size={16} aria-hidden="true" className="hidden peer-checked:block" />
                </label>
              ))}
              <Link to={ROUTES.plugins} className="flex h-12 items-center gap-2.5 rounded-card border border-dashed border-line px-4 text-ink-muted hover:text-ink">
                <Puzzle size={16} aria-hidden="true" />
                {connections.length > 0 ? "Connect another" : "Connect an app"}
              </Link>
            </div>
          </fieldset>
          {skills.length > 0 && (
            <fieldset>
              <legend className="font-medium">Skills it can use</legend>
              <div className="mt-2 flex flex-wrap gap-3">
                {skills.map(({ name, description }) => (
                  <label key={name} title={description} className="flex h-11 max-w-full cursor-pointer items-center gap-2.5 rounded-card border border-line bg-card px-4 text-ink-muted has-checked:border-ink has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-focus">
                    <input type="checkbox" checked={draft.skillNames.includes(name)} onChange={() => toggleSkill(name)} className="peer sr-only" />
                    <span className="truncate">{name}</span>
                    <Check size={16} aria-hidden="true" className="hidden shrink-0 peer-checked:block" />
                  </label>
                ))}
              </div>
            </fieldset>
          )}
          {agentId && <TextArea label="Memory" hint="What the agent saved to remember later" value={draft.memory} onChange={(event) => change({ memory: event.target.value })} />}
          <PermissionsField
            permissions={draft.permissions}
            hasFullAccess={draft.full_access}
            onChange={(permissions) => change({ permissions })}
            onFullAccessChange={(full_access) => change({ full_access })}
          />
          <details>
            <summary className="cursor-pointer rounded-small font-medium">Advanced</summary>
            <div className="mt-4 flex flex-col gap-5">
              <TextField label="Steps per turn" type="number" min={1} max={100} value={draft.max_steps || ""} onChange={(event) => change({ max_steps: Number(event.target.value) })} error={errorOf("max_steps")} className="max-w-52" />
              <label className="flex flex-col gap-2 font-medium">
                Where it works
                <Select value={draft.workspace_mode} onChange={(event) => change({ workspace_mode: event.target.value as WorkspaceMode })} className="w-full font-normal">
                  {Object.entries(WORKSPACE_LABELS).map(([mode, label]) => (
                    <option key={mode} value={mode}>
                      {label}
                    </option>
                  ))}
                </Select>
              </label>
            </div>
          </details>
          {save.error && !FIELDS_WITH_ERROR.includes(failedField ?? "") && <ErrorNotice error={save.error} />}
          <div className="flex flex-wrap items-center gap-3">
            {extraAction}
            <span className="flex-1" />
            <Button variant="secondary" onClick={onCancel}>
              Cancel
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
