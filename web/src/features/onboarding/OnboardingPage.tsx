import { useState } from "react";
import { useWatchOnboarding, type Onboarding } from "../../api/onboarding";
import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { SoloCamp } from "../../shared/penguin3d/SoloCamp";
import { Button } from "../../shared/ui/Button";
import { ModelSelect } from "../../shared/ui/ModelSelect";
import { FirstAgentSteps } from "./FirstAgentSteps";
import { GUIDE, StepActions, StepGuide, StepHeading } from "./StepLayout";
import { ProjectPicker } from "../project/ProjectPicker";
import { ChatGPTRow, ClaudeCodeRow } from "../aiProviders/AccountsSection";
import { KeysSection } from "../aiProviders/KeysSection";
import { OllamaSection } from "../aiProviders/OllamaSection";

const PROVIDERS = { claudeCode: ClaudeCodeRow, chatGPT: ChatGPTRow };
const STEPS = ["Project", "AI", "Agent", "Details"];

export function OnboardingPage() {
  const { data: onboarding, error, refetch } = useWatchOnboarding();
  const [step, setStep] = useState(0);
  const goBack = () => setStep(step - 1);
  const goOn = () => setStep(step + 1);

  return (
    <div className="flex h-full flex-col overflow-y-auto px-5 py-10">
      <main className="m-auto w-full">
        {error && (
          <div className="mx-auto flex max-w-xl flex-col gap-4">
            <ErrorNotice error={error} />
            <Button className="self-center" onClick={() => void refetch()}>
              Try again
            </Button>
          </div>
        )}
        {onboarding && step === 0 && <ProjectStep onboarding={onboarding} onContinue={goOn} />}
        {onboarding && step === 1 && <AIStep onboarding={onboarding} onBack={goBack} onContinue={goOn} />}
        {onboarding && step >= 2 && <FirstAgentSteps isCustomizing={step === 3} onBack={goBack} onContinue={goOn} />}
      </main>
      <ol aria-label="Steps" className="mt-10 flex justify-center gap-2.5">
        {STEPS.map((name, index) => (
          <li key={name} aria-current={index === step ? "step" : undefined} className={`h-2 rounded-full ${index === step ? "w-7 bg-ink" : "w-2 bg-line"}`}>
            <span className="sr-only">{name}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}

function ProjectStep({ onboarding, onContinue }: { onboarding: Onboarding; onContinue: () => void }) {
  return (
    <div className="mx-auto max-w-xl">
      <div className="mb-6">
        <SoloCamp agent={GUIDE} state="waiting" />
      </div>
      <StepHeading title="Welcome to CubeTrail">Which project will your agents work on?</StepHeading>
      <div className="rounded-[20px] border border-line bg-card px-5">
        <ProjectPicker project={onboarding.project} />
      </div>
      <Button className="mt-6 h-12 w-full" disabled={!onboarding.project.valid} onClick={onContinue}>
        Continue
      </Button>
      <p className="mt-5 text-center text-[13px] text-ink-muted">They ask for your approval before changing files or running commands.</p>
    </div>
  );
}

function AIStep({ onboarding, onBack, onContinue }: { onboarding: Onboarding; onBack: () => void; onContinue: () => void }) {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  const needsModel = onboarding.missing.includes("model");
  const isReady = !onboarding.missing.includes("ai") && !needsModel;

  return (
    <div className="mx-auto max-w-xl">
      <StepGuide agent={GUIDE} state={isReady ? "done" : "thinking"} />
      <StepHeading title="Connect an AI">One is enough to start. You can change it later.</StepHeading>
      <div className="flex flex-col gap-3">
        {Object.entries(PROVIDERS).map(([id, Provider]) => (
          <div key={id} className="divide-y divide-line rounded-[20px] border border-line bg-card px-5">
            <Provider />
          </div>
        ))}
        <KeysSection />
        <OllamaSection />
      </div>
      {needsModel && settings && (
        <div className="mt-6">
          <h2 className="font-medium">Which model do your agents use?</h2>
          <ModelSelect label="Agents' model" emptyLabel="Choose a model" value={settings.complex_model} onChange={(complex_model) => update.mutate({ complex_model })} className="mt-2 w-full" />
        </div>
      )}
      {update.error && (
        <div className="mt-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
      <StepActions onBack={onBack}>
        <Button className="h-12 flex-1" disabled={!isReady} onClick={onContinue}>
          Continue
        </Button>
      </StepActions>
    </div>
  );
}
