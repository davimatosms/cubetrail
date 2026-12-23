import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

/** Grupo de linhas com um título, como nas Configurações. */
export function CardSection({ title, note, children }: { title: string; note?: ReactNode; children: ReactNode }) {
  return (
    <section aria-label={title}>
      <h2 className="mb-3 text-[15px] font-semibold">{title}</h2>
      <div className="divide-y divide-line rounded-[20px] border border-line bg-card px-5">{children}</div>
      {note && <p className="mt-3 text-[13px] text-ink-muted">{note}</p>}
    </section>
  );
}

interface CardRowProps {
  Icon?: LucideIcon;
  title: ReactNode;
  description?: ReactNode;
  /** Bolinha verde antes da descrição. */
  isConnected?: boolean;
  children?: ReactNode;
}

export function CardRow({ Icon, title, description, isConnected, children }: CardRowProps) {
  return (
    <div className="flex min-h-13 flex-wrap items-center justify-between gap-x-4 gap-y-2 py-3">
      <div className="flex min-w-0 flex-1 basis-52 items-center gap-4">
        {Icon && (
          <span className="grid size-9 shrink-0 place-items-center rounded-[10px] bg-control">
            <Icon size={18} aria-hidden="true" />
          </span>
        )}
        <div className="min-w-0">
          <div className="font-medium wrap-anywhere">{title}</div>
          {description && (
            <div className="mt-0.5 text-[13px] wrap-anywhere text-ink-muted">
              {isConnected && <span aria-hidden="true" className="mr-2 inline-block size-2 rounded-full bg-success" />}
              {description}
            </div>
          )}
        </div>
      </div>
      {children && <div className="flex max-w-full flex-wrap items-center gap-2">{children}</div>}
    </div>
  );
}
