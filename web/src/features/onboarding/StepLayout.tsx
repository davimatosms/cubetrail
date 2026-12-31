import { useEffect, useRef, type ReactNode } from "react";

export function BackButton({ onClick }: { onClick: () => void }) {
  return (
    <button type="button" onClick={onClick} className="h-13 rounded-full px-5 font-semibold text-ink-night hover:text-ink">
      Back
    </button>
  );
}

export function StepHeading({ title, children }: { title: string; children: ReactNode }) {
  const headingRef = useRef<HTMLHeadingElement>(null);
  // O botão da etapa anterior sumiu com o foco. Daqui, o leitor de tela anuncia a nova etapa.
  useEffect(() => headingRef.current?.focus(), []);

  return (
    <header className="mb-8">
      <h1 ref={headingRef} tabIndex={-1} className="onboarding-title outline-none">
        {title}
      </h1>
      <p className="mt-4 text-section text-pretty text-ink-night">{children}</p>
    </header>
  );
}
