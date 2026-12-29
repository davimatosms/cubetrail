import { useEffect, useRef, type ReactNode } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";
import { Button } from "../../shared/ui/Button";

/** O pinguim da marca, que acompanha a pessoa até ela criar o próprio. */
export const GUIDE = { color: "blue", accessory: "none" } as const;

/** `height` menor nas etapas longas, para o botão de continuar caber na janela. */
export function StepGuide({ agent, state, height = 170, isPlayful }: { agent: Pick<Agent, "color" | "accessory">; state: AgentState; height?: number; isPlayful?: boolean }) {
  return (
    <div className="mb-3 flex justify-center">
      <Penguin3D agent={agent} state={state} height={height} isPlayful={isPlayful} />
    </div>
  );
}

export function StepHeading({ title, children }: { title: string; children: ReactNode }) {
  const headingRef = useRef<HTMLHeadingElement>(null);
  // O botão da etapa anterior sumiu com o foco. Daqui, o leitor de tela anuncia a nova etapa.
  useEffect(() => headingRef.current?.focus(), []);

  return (
    <header className="mb-9 text-center">
      <h1 ref={headingRef} tabIndex={-1} className="text-page font-semibold outline-none">{title}</h1>
      <p className="mt-3 text-ink-muted">{children}</p>
    </header>
  );
}

export function StepActions({ onBack, children }: { onBack: () => void; children: ReactNode }) {
  return (
    <div className="mt-8 flex gap-3">
      <Button variant="secondary" className="h-12 px-10" onClick={onBack}>
        Back
      </Button>
      {children}
    </div>
  );
}
