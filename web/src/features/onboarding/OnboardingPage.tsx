import { useState, type ReactNode } from "react";
import { useNavigate } from "react-router";
import { useAgents } from "../../api/conversations";
import { useCompleteOnboarding, useWatchOnboarding, type Onboarding } from "../../api/onboarding";
import { useSettings, useUpdateSettings } from "../../api/settings";
import { buildAgentPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Mascot } from "../../shared/mascot/Mascot";
import { Button } from "../../shared/ui/Button";
import { ModelSelect } from "../../shared/ui/ModelSelect";
import { ProjectPicker } from "../project/ProjectPicker";
import { ChatGPTRow, ClaudeCodeRow } from "../aiProviders/AccountsSection";
import { KeysSection } from "../aiProviders/KeysSection";
import { OllamaRows } from "../aiProviders/OllamaSection";

const PROVIDERS = { claudeCode: ClaudeCodeRow, chatGPT: ChatGPTRow, ollama: OllamaRows };
const STEPS = ["Projeto", "IA", "Equipe"];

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
              Tentar de novo
            </Button>
          </div>
        )}
        {onboarding && step === 0 && <ProjectStep onboarding={onboarding} onContinue={goOn} />}
        {onboarding && step === 1 && <AIStep onboarding={onboarding} onBack={goBack} onContinue={goOn} />}
        {onboarding && step === 2 && <TeamStep onBack={goBack} />}
      </main>
      <ol aria-label="Passos" className="mt-10 flex justify-center gap-2.5">
        {STEPS.map((name, index) => (
          <li key={name} aria-current={index === step ? "step" : undefined} className={`h-2 rounded-full ${index === step ? "w-7 bg-ink" : "w-2 bg-line"}`}>
            <span className="sr-only">{name}</span>
          </li>
        ))}
      </ol>
    </div>
  );
}

function StepHeading({ title, children }: { title: string; children: ReactNode }) {
  return (
    <header className="mb-9 text-center">
      <h1 className="text-[32px] leading-tight font-semibold">{title}</h1>
      <p className="mt-3 text-ink-muted">{children}</p>
    </header>
  );
}

function ProjectStep({ onboarding, onContinue }: { onboarding: Onboarding; onContinue: () => void }) {
  return (
    <div className="mx-auto max-w-xl">
      <img src="/icon.svg" alt="" width={152} height={152} className="mx-auto mb-8" />
      <StepHeading title="Boas-vindas ao CubeTrail">Em qual projeto seus agentes vão trabalhar?</StepHeading>
      <div className="rounded-[20px] border border-line bg-card px-5">
        <ProjectPicker project={onboarding.project} />
      </div>
      <Button className="mt-6 h-12 w-full" disabled={!onboarding.project.valid} onClick={onContinue}>
        Continuar
      </Button>
      <p className="mt-5 text-center text-[13px] text-ink-muted">Eles pedem sua aprovação antes de alterar arquivos ou rodar comandos.</p>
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
      <StepHeading title="Conecte uma IA">Uma já basta para começar. Dá para mudar depois.</StepHeading>
      <div className="flex flex-col gap-3">
        {Object.entries(PROVIDERS).map(([id, Provider]) => (
          <div key={id} className="divide-y divide-line rounded-[20px] border border-line bg-card px-5">
            <Provider />
          </div>
        ))}
        <KeysSection />
      </div>
      {needsModel && settings && (
        <div className="mt-6">
          <h2 className="font-medium">Qual modelo seus agentes usam?</h2>
          <ModelSelect label="Modelo dos agentes" emptyLabel="Escolha um modelo" value={settings.complex_model} onChange={(complex_model) => update.mutate({ complex_model })} className="mt-2 w-full" />
        </div>
      )}
      {update.error && (
        <div className="mt-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
      <StepActions onBack={onBack}>
        <Button className="h-12 flex-1" disabled={!isReady} onClick={onContinue}>
          Continuar
        </Button>
      </StepActions>
    </div>
  );
}

function TeamStep({ onBack }: { onBack: () => void }) {
  const navigate = useNavigate();
  const { data: agents = [] } = useAgents();
  const complete = useCompleteOnboarding();
  const [host] = agents;

  function finish() {
    complete.mutate(undefined, { onSuccess: () => void navigate(host ? buildAgentPath(host.id) : "/", { replace: true }) });
  }

  return (
    <div className="mx-auto max-w-5xl">
      <StepHeading title="Conheça sua equipe">Você pode ajustar cada agente ou criar outros quando quiser.</StepHeading>
      <ul className="grid grid-cols-[repeat(auto-fit,minmax(200px,1fr))] gap-5">
        {agents.map((agent) => (
          <li key={agent.id} className={`flex flex-col items-center rounded-3xl border bg-card px-6 py-7 text-center ${agent === host ? "border-ink" : "border-line"}`}>
            <Mascot agent={agent} size={120} />
            <h2 className="mt-6 text-lg font-medium">{agent.name}</h2>
            <p className="mt-2 text-ink-muted">{agent.role}</p>
          </li>
        ))}
      </ul>
      <div className="mx-auto max-w-xl">
        {complete.error && (
          <div className="mt-6">
            <ErrorNotice error={complete.error} />
          </div>
        )}
        <StepActions onBack={onBack}>
          <Button className="h-12 flex-1" disabled={complete.isPending} onClick={finish}>
            {host ? `Conversar com ${host.name}` : "Começar"}
          </Button>
        </StepActions>
      </div>
    </div>
  );
}

function StepActions({ onBack, children }: { onBack: () => void; children: ReactNode }) {
  return (
    <div className="mt-8 flex gap-3">
      <Button variant="secondary" className="h-12 px-10" onClick={onBack}>
        Voltar
      </Button>
      {children}
    </div>
  );
}
