import { useState } from "react";
import { useWatchOnboarding, type Onboarding } from "../../api/onboarding";
import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { WelcomeCamp } from "../../shared/penguin3d/WelcomeCamp";
import { Button } from "../../shared/ui/Button";
import { ModelSelect } from "../../shared/ui/ModelSelect";
import { ChatGPTRow, ClaudeCodeRow } from "../aiProviders/AccountsSection";
import { KeysSection } from "../aiProviders/KeysSection";
import { OllamaSection } from "../aiProviders/OllamaSection";
import { ProjectPicker } from "../project/ProjectPicker";
import "./onboarding.css";
import { BackButton, StepHeading } from "./StepLayout";
import { TeamStep } from "./TeamStep";

const STEPS = [
  { name: "Project", view: "welcome" },
  { name: "AI", view: "ai" },
  { name: "Team", view: "team" },
] as const;
const DEFAULT_TEAM = ["architect", "coder", "reviewer", "devops"];
const PLANS = ["claude-code", "chatgpt"];

export function OnboardingPage() {
  const { data: onboarding, error, refetch } = useWatchOnboarding();
  const [step, setStep] = useState<(typeof STEPS)[number]["view"]>("welcome");
  const position = STEPS.findIndex(({ view }) => view === step);
  // Fica aqui para que voltar um passo não perca a escolha.
  const [team, setTeam] = useState(DEFAULT_TEAM);
  const isTeam = step === "team";

  return (
    <div className="relative isolate h-full overflow-hidden bg-canvas">
      <div className="absolute inset-0 -z-10">
        <WelcomeCamp view={step} />
        <div className={`veil-side absolute inset-0 transition-opacity duration-900 ${isTeam ? "opacity-0" : ""}`} />
        <div className={`veil-all absolute inset-0 transition-opacity duration-900 ${isTeam ? "" : "opacity-0"}`} />
      </div>
      <div className="flex h-full flex-col overflow-y-auto px-[clamp(32px,8vw,128px)] pt-10">
        <main key={step} className={`my-auto w-full ${isTeam ? "" : "max-w-[440px]"}`}>
          {error && (
            <div className="flex flex-col items-start gap-4">
              <ErrorNotice error={error} />
              <Button onClick={() => void refetch()}>Try again</Button>
            </div>
          )}
          {onboarding && step === "welcome" && <ProjectStep onboarding={onboarding} onContinue={() => setStep("ai")} />}
          {onboarding && step === "ai" && <AIStep onboarding={onboarding} onBack={() => setStep("welcome")} onContinue={() => setStep("team")} />}
          {onboarding && isTeam && <TeamStep team={team} onChange={setTeam} onBack={() => setStep("ai")} />}
        </main>
        <ol aria-label="Steps" className={`flex shrink-0 gap-2 pt-8 pb-8 ${isTeam ? "justify-center" : ""}`}>
          {STEPS.map(({ name }, index) => (
            <li key={name} aria-current={index === position ? "step" : undefined} className={`h-[3px] w-7 rounded-full transition-colors duration-500 ${index <= position ? "bg-ink" : "bg-ink/20"}`}>
              <span className="sr-only">{name}</span>
            </li>
          ))}
        </ol>
      </div>
    </div>
  );
}

function ProjectStep({ onboarding, onContinue }: { onboarding: Onboarding; onContinue: () => void }) {
  return (
    <div className="step-enter">
      <StepHeading title="Welcome to CubeTrail">A team of AI agents that works on your project with you.</StepHeading>
      <ProjectPicker project={onboarding.project}>
        <Button className="h-13 px-7" disabled={!onboarding.project.valid} onClick={onContinue}>
          Continue
        </Button>
      </ProjectPicker>
      <p className="mt-5 text-detail text-ink-night">You can add more projects later. Agents ask for your approval before changing files or running commands.</p>
    </div>
  );
}

function AIStep({ onboarding, onBack, onContinue }: { onboarding: Onboarding; onBack: () => void; onContinue: () => void }) {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  // Quem já usa uma chave ou o Ollama encontra a sua opção aberta.
  const [showsOthers, setShowsOthers] = useState(() => onboarding.ready_providers.length > 0 && !onboarding.ready_providers.some((id) => PLANS.includes(id)));
  const needsModel = onboarding.missing.includes("model");
  const isReady = !onboarding.missing.includes("ai") && !needsModel;

  return (
    <div className="step-enter">
      <StepHeading title="Connect your AI">Use the plan you already pay for. One is enough to start.</StepHeading>
      <div>
        <div className="glass divide-y divide-ink/10 px-5">
          <ClaudeCodeRow />
          <ChatGPTRow />
        </div>
        <button type="button" aria-expanded={showsOthers} onClick={() => setShowsOthers(!showsOthers)} className="mt-3 rounded-small py-1 text-detail text-ink-night hover:text-ink">
          {showsOthers ? "Fewer options" : "Other options"}
        </button>
        {showsOthers && (
          <div className="mt-2 flex flex-col gap-3">
            <KeysSection />
            <OllamaSection />
          </div>
        )}
        {needsModel && settings && (
          <div className="mt-5">
            <h2 className="font-medium">Which model do your agents use?</h2>
            <ModelSelect label="Agents' model" emptyLabel="Choose a model" value={settings.complex_model} onChange={(complex_model) => update.mutate({ complex_model })} className="mt-2 w-full" />
          </div>
        )}
        {update.error && (
          <div className="mt-3">
            <ErrorNotice error={update.error} />
          </div>
        )}
      </div>
      <div className="mt-5 flex gap-2">
        <Button className="h-13 px-7" disabled={!isReady} onClick={onContinue}>
          Continue
        </Button>
        <BackButton onClick={onBack} />
      </div>
    </div>
  );
}
