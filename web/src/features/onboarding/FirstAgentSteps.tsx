import { useState } from "react";
import { useNavigate } from "react-router";
import { useAgentTemplates, type AgentTemplate } from "../../api/agentTemplates";
import { ApiError } from "../../api/client";
import { useCompleteOnboarding } from "../../api/onboarding";
import { useSettings } from "../../api/settings";
import { useSkills } from "../../api/skills";
import type { Skill } from "../../domain/skill";
import { buildAgentPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { TextArea } from "../../shared/ui/TextArea";
import { TextField } from "../../shared/ui/TextField";
import { applyTemplate, createBlankDraft, type AgentDraft } from "../agents/agentDraft";
import { ColorOptions } from "../agents/AppearancePanel";
import { TemplateGrid } from "../agents/TemplateGrid";
import { useSaveAgent } from "../agents/useSaveAgent";
import { GUIDE, StepActions, StepGuide, StepHeading } from "./StepLayout";

interface FirstAgentStepsProps {
  isCustomizing: boolean;
  onBack: () => void;
  onContinue: () => void;
}

export function FirstAgentSteps(props: FirstAgentStepsProps) {
  const settings = useSettings();
  const skills = useSkills();
  const templates = useAgentTemplates();
  const error = settings.error ?? skills.error ?? templates.error;
  if (error) return <ErrorNotice error={error} />;
  if (!settings.data || !skills.data || !templates.data) return null;
  return <Steps {...props} blank={createBlankDraft(settings.data.max_steps, skills.data.map(({ name }) => name))} skills={skills.data} templates={templates.data} />;
}

/** Os dois passos dividem o rascunho, para que voltar não perca nada nem crie o agente duas vezes. */
function Steps({ isCustomizing, onBack, onContinue, blank, skills, templates }: FirstAgentStepsProps & { blank: AgentDraft; skills: Skill[]; templates: AgentTemplate[] }) {
  const navigate = useNavigate();
  const [template, setTemplate] = useState<AgentTemplate | null>(templates[0] ?? null);
  const [draft, setDraft] = useState(() => applyTemplate(blank, template));
  const save = useSaveAgent(blank, [], skills);
  const complete = useCompleteOnboarding();
  const change = (changes: Partial<AgentDraft>) => setDraft((current) => ({ ...current, ...changes }));
  const failure = save.error ?? complete.error;
  const errorOf = (field: string) => (save.error instanceof ApiError && save.error.field === field ? save.error.message : undefined);

  function select(next: AgentTemplate | null) {
    setTemplate(next);
    setDraft(applyTemplate(blank, next));
  }

  function finish() {
    save.mutate(draft, { onSuccess: ({ id }) => complete.mutate(undefined, { onSuccess: () => void navigate(buildAgentPath(id), { replace: true, state: { isFirstAgent: true } }) }) });
  }

  if (!isCustomizing) {
    return (
      <div className="mx-auto max-w-4xl">
        <StepGuide agent={GUIDE} state="waiting" height={100} />
        <StepHeading title="Create your first agent">Start from a template or from scratch. You can create others later.</StepHeading>
        <TemplateGrid templates={templates} selected={template} onSelect={select} />
        <div className="mx-auto max-w-xl">
          <StepActions onBack={onBack}>
            <Button className="h-12 flex-1" onClick={onContinue}>
              Continue
            </Button>
          </StepActions>
        </div>
      </div>
    );
  }
  return (
    <form
      noValidate
      className="mx-auto max-w-xl"
      onSubmit={(event) => {
        event.preventDefault();
        finish();
      }}
    >
      <StepGuide agent={draft} state="waiting" height={130} isPlayful />
      <StepHeading title="Make it yours">Everything here can change later.</StepHeading>
      <fieldset className="mb-6 flex flex-wrap justify-center gap-2">
        <legend className="sr-only">Color</legend>
        <ColorOptions color={draft.color} onChange={(color) => change({ color })} />
      </fieldset>
      <div className="flex flex-col gap-5">
        <TextField label="Name" value={draft.name} onChange={(event) => change({ name: event.target.value })} error={errorOf("name")} />
        <TextField label="What it does" value={draft.role} onChange={(event) => change({ role: event.target.value })} error={errorOf("role")} />
        <TextArea label="Instructions" value={draft.instructions} onChange={(event) => change({ instructions: event.target.value })} placeholder="How should this agent work and answer?" />
        {failure && !errorOf("name") && !errorOf("role") && <ErrorNotice error={failure} />}
      </div>
      <StepActions onBack={onBack}>
        <Button type="submit" className="h-12 min-w-0 flex-1" disabled={!draft.name.trim() || save.isPending || complete.isPending}>
          <span className="truncate">Create {draft.name.trim() || "agent"}</span>
        </Button>
      </StepActions>
    </form>
  );
}
