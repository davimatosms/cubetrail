import { Check } from "lucide-react";
import { useNavigate } from "react-router";
import { useAgentTemplates } from "../../api/agentTemplates";
import { useCompleteOnboarding } from "../../api/onboarding";
import { buildAgentPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button } from "../../shared/ui/Button";
import { BackButton, StepHeading } from "./StepLayout";

interface TeamStepProps {
  team: string[];
  onChange: (team: string[]) => void;
  onBack: () => void;
}

export function TeamStep({ team, onChange, onBack }: TeamStepProps) {
  const navigate = useNavigate();
  const templates = useAgentTemplates();
  const complete = useCompleteOnboarding();
  const error = templates.error ?? complete.error;

  function toggle(id: string) {
    onChange(team.includes(id) ? team.filter((other) => other !== id) : [...team, id]);
  }

  function start() {
    complete.mutate(team, { onSuccess: ({ agent_ids: [first] }) => void navigate(first ? buildAgentPath(first) : "/", { replace: true, state: { isFirstAgent: true } }) });
  }

  return (
    <div className="step-enter flex flex-col items-center text-center">
      <StepHeading title="Meet your team">Keep who you want. You can change names, looks and instructions later.</StepHeading>
      <div role="group" aria-label="Agents" className="grid w-full max-w-[1064px] grid-cols-5 gap-4 pt-2 max-md:grid-cols-3">
        {templates.data?.map((template) => {
          const isChosen = team.includes(template.id);
          return (
            <button key={template.id} type="button" aria-pressed={isChosen} disabled={complete.isPending} onClick={() => toggle(template.id)} className="team-card relative flex flex-col items-center rounded-panel px-3 pt-7 pb-6">
              <span className="team-card-face">
                <AgentAvatar agent={template} size={104} isCalm />
              </span>
              <span className={`mt-4 text-title font-semibold ${isChosen ? "" : "text-ink-night"}`}>{template.name}</span>
              <span className="mt-1.5 text-detail text-ink-night">{template.role}</span>
              <span aria-hidden="true" className={`absolute top-3 right-3 grid size-6 place-items-center rounded-full ${isChosen ? "bg-ink text-ink-inverse" : "border border-ink/30"}`}>
                {isChosen && <Check size={14} strokeWidth={3} />}
              </span>
            </button>
          );
        })}
      </div>
      {error && (
        <div className="mt-5">
          <ErrorNotice error={error} />
        </div>
      )}
      <div className="mt-8 flex items-center gap-2">
        <BackButton onClick={onBack} />
        <Button className="h-13 px-7" disabled={!templates.data || team.length === 0 || complete.isPending} onClick={start}>
          {team.length === 0 ? "Choose at least one" : `Start with ${team.length} agent${team.length === 1 ? "" : "s"}`}
        </Button>
      </div>
    </div>
  );
}
