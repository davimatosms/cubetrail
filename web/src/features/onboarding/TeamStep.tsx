import { Check } from "lucide-react";
import { useNavigate } from "react-router";
import { groupTemplates, useAgentTemplates } from "../../api/agentTemplates";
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
      {groupTemplates(templates.data ?? []).map(([group, members]) => (
        <div key={group} role="group" aria-label={group} className="mb-5 w-full max-w-[1064px] text-left">
          <p aria-hidden="true" className="mb-3 text-body font-semibold text-ink-night">
            {group}
          </p>
          <div className="grid grid-cols-4 gap-4 max-md:grid-cols-2">
            {members.map((template) => {
              const isChosen = team.includes(template.id);
              return (
                <button key={template.id} type="button" aria-pressed={isChosen} disabled={complete.isPending} onClick={() => toggle(template.id)} className="team-card relative flex items-center gap-4 rounded-panel p-4 text-left max-sm:flex-col max-sm:text-center">
                  <span className="team-card-face">
                    <AgentAvatar agent={template} size={84} isCalm />
                  </span>
                  <span className="min-w-0 sm:pr-5">
                    <span className={`block text-title font-semibold ${isChosen ? "" : "text-ink-night"}`}>{template.name}</span>
                    <span className="mt-1 block text-detail text-ink-night">{template.role}</span>
                  </span>
                  <span aria-hidden="true" className={`absolute top-3 right-3 grid size-6 place-items-center rounded-full ${isChosen ? "bg-ink text-ink-inverse" : "border border-ink/30"}`}>
                    {isChosen && <Check size={14} strokeWidth={3} />}
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      ))}
      {error && (
        <div className="mt-5">
          <ErrorNotice error={error} />
        </div>
      )}
      <div className="mt-4 flex items-center gap-2">
        <BackButton onClick={onBack} />
        <Button className="h-13 px-7" disabled={!templates.data || team.length === 0 || complete.isPending} onClick={start}>
          {team.length === 0 ? "Choose at least one" : `Start with ${team.length} agent${team.length === 1 ? "" : "s"}`}
        </Button>
      </div>
    </div>
  );
}
