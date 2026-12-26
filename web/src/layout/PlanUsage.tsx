import { useState, type ReactNode } from "react";
import { useChatGPT, useClaudeCode, useClaudeCodeUsage, type UsageWindow } from "../api/aiProviders";
import { formatActivityTime, formatMoment, formatTimeLeft } from "../shared/time/formatActivityTime";

/** Item da lateral que mostra o uso do plano enquanto está sob o mouse ou o foco. */
export function PlanUsage({ isEnabled, children }: { isEnabled: boolean; children: ReactNode }) {
  const [place, setPlace] = useState<{ left: number; bottom: number } | null>(null);
  if (!isEnabled) return <li>{children}</li>;

  function open(item: HTMLElement) {
    const { right, bottom } = item.getBoundingClientRect();
    setPlace({ left: right, bottom: window.innerHeight - bottom });
  }
  return (
    <li
      onMouseEnter={(event) => open(event.currentTarget)}
      onMouseLeave={() => setPlace(null)}
      onFocus={(event) => open(event.currentTarget)}
      onBlur={(event) => !event.currentTarget.contains(event.relatedTarget) && setPlace(null)}
      onKeyDown={(event) => event.key === "Escape" && setPlace(null)}
    >
      {children}
      {/* Fixo na janela, porque a lateral rola e cortaria o cartão. O espaço à esquerda e embaixo deixa o mouse chegar até ele. */}
      {place && (
        <div className="fixed z-20 pb-10 pl-3" style={place}>
          <UsageCard />
        </div>
      )}
    </li>
  );
}

function UsageCard() {
  const { data: claude } = useClaudeCode();
  const { data: usage } = useClaudeCodeUsage();
  const { data: chatGPT } = useChatGPT();
  const now = new Date();
  if (!claude?.signed_in && !chatGPT?.signed_in) return null;
  return (
    <section aria-label="Plan usage" className="flex w-78 flex-col gap-4 rounded-panel border border-line bg-card p-4 text-detail text-ink-muted shadow-float">
      {claude?.signed_in && (
        <>
          <p className="flex justify-between gap-2">
            <span className="text-title font-semibold text-ink">Plan usage</span>
            <span>Claude{claude.plan && <span className="capitalize"> {claude.plan}</span>}</span>
          </p>
          {usage?.five_hours && <Limit name="Last 5 hours" limit={usage.five_hours} resets={`Resets in ${formatTimeLeft(new Date(usage.five_hours.resets_at), now)}`} />}
          {usage?.week && <Limit name="This week" limit={usage.week} resets={`Resets ${formatMoment(new Date(usage.week.resets_at), now)}`} />}
          <p className="text-label">{usage?.updated_at ? `Updated at the last answer, ${formatActivityTime(new Date(usage.updated_at), now)}` : "Shows up after the next answer from Claude."}</p>
        </>
      )}
      {chatGPT?.signed_in && (
        <div className={claude?.signed_in ? "border-t border-line pt-4" : ""}>
          <p className="flex justify-between gap-2">
            <span className="font-semibold text-ink">ChatGPT</span>
            <a href={chatGPT.usage_page} target="_blank" rel="noreferrer" className="font-medium text-news hover:underline">
              See usage
            </a>
          </p>
          <p>ChatGPT shows it on its own page.</p>
        </div>
      )}
    </section>
  );
}

function Limit({ name, limit, resets }: { name: string; limit: UsageWindow; resets: string }) {
  return (
    <div>
      <p className="flex justify-between text-body text-ink">
        <span className="font-semibold">{name}</span>
        <span>{limit.used_percent}% used</span>
      </p>
      <div role="meter" aria-label={name} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.min(100, limit.used_percent)} className="my-2 h-2 overflow-hidden rounded-full bg-line">
        <div className="h-full rounded-full bg-news" style={{ width: `${Math.min(100, limit.used_percent)}%` }} />
      </div>
      <p>{resets}</p>
    </div>
  );
}
