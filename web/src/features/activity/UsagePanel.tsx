import { useState } from "react";
import { useUsage } from "../../api/activity";
import { useAgents } from "../../api/conversations";
import type { UsageOrigin, UsagePeriod, UsageReport } from "../../domain/usage";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Mascot } from "../../shared/mascot/Mascot";

const PERIODS: { days: UsagePeriod; label: string }[] = [
  { days: 1, label: "Hoje" },
  { days: 7, label: "7 dias" },
  { days: 30, label: "30 dias" },
];

const ORIGINS: { origin: UsageOrigin; label: string }[] = [
  { origin: "local", label: "No seu computador" },
  { origin: "plan", label: "No seu plano" },
  { origin: "key", label: "Com chave de API" },
];

const formatTokens = (tokens: number) => tokens.toLocaleString("pt-BR");

export function UsagePanel() {
  const [period, setPeriod] = useState<UsagePeriod>(1);
  const { data: usage, error } = useUsage(period);

  return (
    <aside aria-label="Uso" className="w-100 shrink-0 overflow-y-auto rounded-2xl bg-panel px-8 py-9 max-xl:w-full max-xl:overflow-visible max-lg:px-5">
      <h2 className="text-xl font-semibold">Uso</h2>
      <fieldset className="mt-4">
        <legend className="sr-only">Período</legend>
        <div className="flex rounded-xl bg-card p-1">
          {PERIODS.map(({ days, label }) => (
            <label key={days} className="flex-1 cursor-pointer rounded-lg py-1.5 text-center text-[13px] text-ink-muted has-checked:bg-line has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-ink">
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
      <section aria-label="Tokens usados" className="pb-6">
        <h3 className="text-[13px] text-ink-muted">Tokens usados</h3>
        <p className="text-[40px] leading-tight font-semibold">{formatTokens(total.total)}</p>
        <p className="text-[13px] text-ink-muted">
          {formatTokens(total.tokens_in)} lidos e {formatTokens(total.tokens_out)} escritos
          {total.cached_tokens > 0 && `. Do que foi lido, ${cachedShare}% veio do cache`}
        </p>
      </section>
      <section aria-label="Por agente" className="py-6">
        <h3 className="font-semibold">Por agente</h3>
        <ul className="mt-4 flex flex-col gap-5">
          {agents
            .map((agent) => ({ agent, tokens: spentByAgent.find(({ agent_id }) => agent_id === agent.id)?.total ?? 0 }))
            .toSorted((first, second) => second.tokens - first.tokens)
            .map(({ agent, tokens }) => (
              <li key={agent.id} className="flex items-center gap-3.5">
                <Mascot agent={agent} size={34} />
                <div className="min-w-0 flex-1">
                  <p className="flex justify-between gap-3">
                    <span className="truncate font-medium">{agent.name}</span>
                    {tokens > 0 ? formatTokens(tokens) : <span className="text-ink-muted">Sem uso</span>}
                  </p>
                  <div aria-hidden="true" className="mt-1.5 h-2 rounded-full bg-bubble">
                    <div className="h-2 rounded-full bg-ink" style={{ width: `${(tokens / highest) * 100}%` }} />
                  </div>
                </div>
              </li>
            ))}
          {fromDeleted > 0 && (
            <li className="flex justify-between text-ink-muted">
              Agentes apagados <span>{formatTokens(fromDeleted)}</span>
            </li>
          )}
        </ul>
      </section>
      <section aria-label="Onde rodou" className="py-6">
        <h3 className="font-semibold">Onde rodou</h3>
        {models.length === 0 && <p className="mt-3 text-ink-muted">Nada neste período.</p>}
        <dl className="mt-4 flex flex-col gap-4">
          {ORIGINS.filter(({ origin }) => origins[origin].total > 0).map(({ origin, label }) => (
            <div key={origin}>
              <div className="flex justify-between gap-3">
                <dt className="font-medium">{label}</dt>
                <dd>{formatTokens(origins[origin].total)}</dd>
              </div>
              <dd className="text-[13px] wrap-anywhere text-ink-muted">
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
