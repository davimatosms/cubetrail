import type { ReactNode } from "react";
import { getErrorMessage } from "../../api/client";

export function ErrorNotice({ error, children }: { error: unknown; children?: ReactNode }) {
  return (
    <div role="alert" className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-line bg-card px-4 py-3 text-danger">
      <span className="first-letter:uppercase">{getErrorMessage(error)}</span>
      {children}
    </div>
  );
}

/** Tela inteira para quando não há o que mostrar. */
export function EmptyState({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <main className="flex flex-1 flex-col items-center justify-center rounded-panel bg-panel p-8 text-center">
      <h1 className="text-section font-semibold">{title}</h1>
      <div className="mt-2 max-w-md text-ink-muted">{children}</div>
    </main>
  );
}
