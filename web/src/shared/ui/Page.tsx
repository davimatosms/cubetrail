import type { ReactNode } from "react";

interface PageProps {
  title: string;
  description?: string;
  action?: ReactNode;
  children: ReactNode;
}

export function Page({ title, description, action, children }: PageProps) {
  return (
    <main className="min-w-0 flex-1 overflow-y-auto rounded-2xl bg-panel px-12 py-9 max-lg:px-5 max-lg:py-6">
      <header className="mb-8 flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-[26px] leading-tight font-semibold">{title}</h1>
          {description && <p className="mt-2 text-ink-muted">{description}</p>}
        </div>
        {action}
      </header>
      {children}
    </main>
  );
}
