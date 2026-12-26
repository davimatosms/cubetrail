import type { ReactNode } from "react";
import { Button } from "../../shared/ui/Button";

export function StepHeading({ title, children }: { title: string; children: ReactNode }) {
  return (
    <header className="mb-9 text-center">
      <h1 className="text-[32px] leading-tight font-semibold">{title}</h1>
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
