import { useDeferredValue, useState } from "react";
import { Link } from "react-router";
import { buildExportUrl, useActions } from "../../api/actionLog";
import { useAgents } from "../../api/conversations";
import { describeDecision, OUTCOME_LABELS, type ActionRecord } from "../../domain/actionLog";
import { buildThreadPath, ROUTES } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { formatMoment } from "../../shared/time/formatActivityTime";
import { Button } from "../../shared/ui/Button";
import { Page } from "../../shared/ui/Page";
import { Select } from "../../shared/ui/Select";

export function ActionLogPage() {
  const { data: agents = [] } = useAgents();
  const [agentId, setAgentId] = useState("");
  const [typed, setTyped] = useState("");
  const search = { agentId, text: useDeferredValue(typed.trim()) };
  const { data, error, hasNextPage, isFetchingNextPage, fetchNextPage } = useActions(search);
  const actions = data?.pages.flatMap((page) => page.actions) ?? [];

  return (
    <Page
      title="Action log"
      description="What your agents did in the last 90 days, and who allowed it."
      action={
        <Link to={ROUTES.activity} className="text-sm text-ink-muted underline underline-offset-2 hover:text-ink">
          Back to Activity
        </Link>
      }
    >
      <div className="mb-6 flex flex-wrap items-center gap-3">
        <input
          type="search"
          value={typed}
          onChange={(event) => setTyped(event.target.value)}
          aria-label="Search the log"
          placeholder="Command, site, file or rule"
          className="min-w-52 flex-1 rounded-xl border border-line bg-card px-4 py-2.5 outline-none placeholder:text-ink-muted focus-visible:border-ink"
        />
        <Select aria-label="Filter by agent" value={agentId} onChange={(event) => setAgentId(event.target.value)} className="w-44">
          <option value="">All agents</option>
          {agents.map(({ id, name }) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </Select>
        <a href={buildExportUrl(search)} download className="rounded-full bg-bubble px-5 py-2.5 text-sm font-semibold hover:brightness-125">
          Export CSV
        </a>
      </div>
      {error && <ErrorNotice error={error} />}
      {data && actions.length === 0 && <p className="rounded-[18px] border border-dashed border-line p-8 text-center text-ink-muted">{typed.trim() || agentId ? "Nothing found." : "Nothing here yet."}</p>}
      <ul className="divide-y divide-line">
        {actions.map((action) => (
          <ActionRow key={action.position} action={action} />
        ))}
      </ul>
      {hasNextPage && (
        <Button variant="secondary" className="mx-auto mt-6 block" disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
          Show older
        </Button>
      )}
      <p className="mt-6 text-[13px] text-ink-muted">The data sent to apps and the results are not kept here. What looks like a password or key is hidden, but check the file before sharing it.</p>
    </Page>
  );
}

function ActionRow({ action }: { action: ActionRecord }) {
  return (
    <li className="py-3.5">
      <p className="flex flex-wrap items-baseline justify-between gap-x-4">
        <span className="min-w-0 font-medium wrap-anywhere">{action.title}</span>
        <time dateTime={action.at} className="text-[13px] text-ink-muted">
          {formatMoment(new Date(action.at), new Date())}
        </time>
      </p>
      {action.target && <code className="mt-1 block max-h-32 overflow-auto text-xs whitespace-pre-wrap wrap-anywhere">{action.target}</code>}
      <p className="mt-1 text-[13px] text-ink-muted">
        <span className={action.outcome === "failed" ? "text-danger" : undefined}>{OUTCOME_LABELS[action.outcome]}</span>
        {" · "}
        {describeDecision(action)}
        {" · "}
        {action.owner_id ? (
          <Link to={buildThreadPath(action.owner_id, action.thread_id)} className="underline underline-offset-2 hover:text-ink">
            {action.agent_name}
          </Link>
        ) : (
          action.agent_name
        )}
      </p>
    </li>
  );
}
