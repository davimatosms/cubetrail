import { useState } from "react";
import { Link, useNavigate } from "react-router";
import { useActivity } from "../../api/activity";
import { useAgents, usePendingApprovals } from "../../api/conversations";
import { describeActivity, type Activity } from "../../domain/activity";
import type { Agent } from "../../domain/agent";
import type { FileChange } from "../../domain/fileChange";
import { buildNewThreadPath, buildThreadPath, ROUTES } from "../../routes";
import { EmptyScene } from "../../shared/feedback/EmptyScene";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { describeDay, timeFormatter } from "../../shared/time/formatActivityTime";
import { Button } from "../../shared/ui/Button";
import { Select } from "../../shared/ui/Select";
import { ApprovalCard } from "../approvals/ApprovalCard";
import { FileChangePanel } from "../approvals/FileChangePanel";
import { Camp } from "./Camp";
import { UsagePanel } from "./UsagePanel";

export function ActivityPage() {
  const { data: agents = [] } = useAgents();
  const [agentId, setAgentId] = useState("");
  const [openFiles, setOpenFiles] = useState<FileChange[]>([]);

  return (
    <div className="flex min-w-0 flex-1 gap-1 max-xl:flex-col max-xl:overflow-y-auto">
      <main className="min-w-0 flex-1 overflow-y-auto rounded-panel bg-panel px-12 py-9 max-xl:overflow-visible max-lg:px-5">
        <header className="mb-7 flex flex-wrap items-center justify-between gap-4">
          <h1 className="text-page font-semibold">Activity</h1>
          <Link to={ROUTES.actionLog} className="ml-auto text-body text-ink-muted underline underline-offset-2 hover:text-ink">
            Action log
          </Link>
          <Select aria-label="Filter by agent" value={agentId} onChange={(event) => setAgentId(event.target.value)} className="w-44">
            <option value="">All agents</option>
            {agents.map(({ id, name }) => (
              <option key={id} value={id}>
                {name}
              </option>
            ))}
          </Select>
        </header>
        <Camp agents={agents} />
        <div className="flex flex-col gap-8">
          <PendingSection agents={agents} agentId={agentId} onOpenFiles={setOpenFiles} />
          <HistorySection agents={agents} agentId={agentId} />
        </div>
      </main>
      {openFiles.length > 0 ? <FileChangePanel key={openFiles.map(({ path }) => path).join()} files={openFiles} onClose={() => setOpenFiles([])} /> : <UsagePanel />}
    </div>
  );
}

interface SectionProps {
  agents: Agent[];
  /** Vazio quando não há filtro. */
  agentId: string;
}

/** O cartão é o mesmo da conversa: quem aprova precisa ver tudo o que vai acontecer. */
function PendingSection({ agents, agentId, onOpenFiles }: SectionProps & { onOpenFiles: (files: FileChange[]) => void }) {
  const { data: approvals = [], error } = usePendingApprovals();
  const visible = approvals.filter((approval) => !agentId || approval.agent_id === agentId);
  if (error) return <ErrorNotice error={error} />;
  if (visible.length === 0) return null;

  return (
    <section aria-label="Waiting for you">
      <h2 className="mb-4 text-title font-semibold text-attention">Waiting for you</h2>
      <ul className="flex flex-col gap-4">
        {visible.map((approval) => {
          const agent = agents.find(({ id }) => id === approval.agent_id);
          return (
            <li key={approval.id} className="flex items-start gap-4">
              {agent && (
                <Link to={buildThreadPath(agent.id, approval.thread_id)} aria-label={`Open conversation with ${agent.name}`} title={agent.name} className="mt-2 rounded-field">
                  <AgentAvatar agent={agent} size={40} />
                </Link>
              )}
              <ApprovalCard approval={approval} onOpenFiles={onOpenFiles} />
            </li>
          );
        })}
      </ul>
    </section>
  );
}

function HistorySection({ agents, agentId }: SectionProps) {
  const navigate = useNavigate();
  const { data, error, isFetchingNextPage, hasNextPage, fetchNextPage } = useActivity(agentId);
  if (error) return <ErrorNotice error={error} />;
  if (!data) return null;
  const activities = data.pages.flatMap(({ activity }) => activity);
  if (activities.length === 0) {
    const filteredAgent = agents.find(({ id }) => id === agentId);
    const starter = filteredAgent ?? agents.find(({ hidden }) => !hidden);
    // Sem pinguim: a equipe já está no acampamento, logo acima.
    return (
      <EmptyScene title={filteredAgent ? `Nothing from ${filteredAgent.name} yet` : "The trail starts here"} action={starter && <Button onClick={() => void navigate(buildNewThreadPath(starter.id))}>Start a conversation</Button>}>
        What your agents do shows up here, step by step.
      </EmptyScene>
    );
  }

  return (
    <>
      {Object.entries(Object.groupBy(activities, ({ at }) => describeDay(new Date(at), new Date()))).map(([day, entries = []]) => (
        <section key={day} aria-label={day}>
          <h2 className="mb-2 text-title font-semibold">{day}</h2>
          <ul className="divide-y divide-line">
            {entries.map((activity) => (
              <ActivityRow key={activity.id} activity={activity} agent={agents.find(({ id }) => id === activity.agent_id)} />
            ))}
          </ul>
        </section>
      ))}
      {hasNextPage && (
        <Button variant="secondary" className="self-center" disabled={isFetchingNextPage} onClick={() => void fetchNextPage()}>
          Show older
        </Button>
      )}
    </>
  );
}

function ActivityRow({ activity, agent }: { activity: Activity; agent?: Agent }) {
  if (!agent) return null;
  const isFailure = activity.status === "failed";
  return (
    <li>
      <Link to={buildThreadPath(agent.id, activity.thread_id)} className="flex items-center gap-5 rounded-field px-1 py-3 hover:bg-card">
        <AgentAvatar agent={agent} size={36} />
        <span className="min-w-0 flex-1">
          <span className="flex justify-between gap-3">
            <span className="font-medium">{agent.name}</span>
            <time dateTime={activity.at} className="text-detail text-ink-muted">
              {timeFormatter.format(new Date(activity.at))}
            </time>
          </span>
          <span className={`block truncate text-detail ${isFailure ? "text-danger" : "text-ink-muted"}`}>{describeActivity(activity)}</span>
        </span>
      </Link>
    </li>
  );
}
