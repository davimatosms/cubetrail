import { useState } from "react";
import { useUsage } from "../../api/activity";
import { useAgents } from "../../api/conversations";
import type { UsageOrigin, UsagePeriod, UsageReport } from "../../domain/usage";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";

const PERIODS: { days: UsagePeriod; label: string }[] = [
  { days: 1, label: "Today" },
  { days: 7, label: "7 days" },
  { days: 30, label: "30 days" },
];

const ORIGINS: { origin: UsageOrigin; label: string }[] = [
  { origin: "local", label: "On your computer" },
  { origin: "plan", label: "On your plan" },
  { origin: "key", label: "With an API key" },
];

const formatTokens = (tokens: number) => tokens.toLocaleString("en-US");

export function UsagePanel() {
  const [period, setPeriod] = useState<UsagePeriod>(1);
  const { data: usage, error } = useUsage(period);

  return (
    <aside aria-label="Usage" className="w-100 shrink-0 overflow-y-auto rounded-panel bg-panel px-8 py-9 max-xl:w-full max-xl:overflow-visible max-lg:px-5">
      <h2 className="text-section font-semibold">Usage</h2>
      <fieldset className="mt-4">
        <legend className="sr-only">Period</legend>
        <div className="flex rounded-field bg-card p-1">
          {PERIODS.map(({ days, label }) => (
            <label key={days} className="flex-1 cursor-pointer rounded-small py-1.5 text-center text-detail text-ink-muted has-checked:bg-line has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-focus">
              <input type="radio" name="period" checked={period === days} onChange={() => setPeriod(days)} className="sr-only" />
              {label}
            </label>
          ))}
        </div>
      </fieldset>
      {error && (
        <div className="mt-6">
          <ErrorNotice error={error} />
        </div>
      )}
      {usage && <UsageDetails usage={usage} />}
    </aside>
  );
}

function UsageDetails({ usage: { total, agents: spentByAgent, models, origins } }: { usage: UsageReport }) {
  const { data: agents = [] } = useAgents();
  const highest = Math.max(1, ...spentByAgent.map((spent) => spent.total));
  const cachedShare = total.tokens_in > 0 ? Math.round((total.cached_tokens / total.tokens_in) * 100) : 0;
  const known = spentByAgent.reduce((sum, spent) => sum + (agents.some(({ id }) => id === spent.agent_id) ? spent.total : 0), 0);
  const fromDeleted = agents.length > 0 ? total.total - known : 0;

  return (
    <div className="mt-8 divide-y divide-line">
      <section aria-label="Tokens used" className="pb-6">
        <h3 className="text-detail text-ink-muted">Tokens used</h3>
        <p className="text-figure font-semibold">{formatTokens(total.total)}</p>
        <p className="text-detail text-ink-muted">
          {formatTokens(total.tokens_in)} read and {formatTokens(total.tokens_out)} written
          {total.cached_tokens > 0 && `. ${cachedShare}% of what was read came from the cache`}
        </p>
      </section>
      <section aria-label="By agent" className="py-6">
        <h3 className="font-semibold">By agent</h3>
        <ul className="mt-4 flex flex-col gap-5">
          {agents
            .map((agent) => ({ agent, tokens: spentByAgent.find(({ agent_id }) => agent_id === agent.id)?.total ?? 0 }))
            .toSorted((first, second) => second.tokens - first.tokens)
            .map(({ agent, tokens }) => (
              <li key={agent.id} className="flex items-center gap-3.5">
                <AgentAvatar agent={agent} size={34} />
                <div className="min-w-0 flex-1">
                  <p className="flex justify-between gap-3">
                    <span className="truncate font-medium">{agent.name}</span>
                    {tokens > 0 ? formatTokens(tokens) : <span className="shrink-0 text-ink-muted">No usage</span>}
                  </p>
                  <div aria-hidden="true" className="mt-1.5 h-2 rounded-full bg-bubble">
                    <div className="h-2 rounded-full bg-ink" style={{ width: `${(tokens / highest) * 100}%` }} />
                  </div>
                </div>
              </li>
            ))}
          {fromDeleted > 0 && (
            <li className="flex justify-between text-ink-muted">
              Deleted agents <span>{formatTokens(fromDeleted)}</span>
            </li>
          )}
        </ul>
      </section>
      <section aria-label="Where it ran" className="py-6">
        <h3 className="font-semibold">Where it ran</h3>
        {models.length === 0 && <p className="mt-3 text-ink-muted">Nothing in this period.</p>}
        <dl className="mt-4 flex flex-col gap-4">
          {ORIGINS.filter(({ origin }) => origins[origin].total > 0).map(({ origin, label }) => (
            <div key={origin}>
              <div className="flex justify-between gap-3">
                <dt className="font-medium">{label}</dt>
                <dd>{formatTokens(origins[origin].total)}</dd>
              </div>
              <dd className="text-detail wrap-anywhere text-ink-muted">
                {models
                  .filter((spent) => spent.origin === origin)
                  .map(({ model, provider }) => model || provider)
                  .join(", ")}
              </dd>
            </div>
          ))}
        </dl>
      </section>
    </div>
  );
}
