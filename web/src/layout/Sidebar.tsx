import { Activity, ChevronRight, Clock, Download, FolderOpen, Plus, Puzzle, Search, Settings2, type LucideIcon } from "lucide-react";
import { useState } from "react";
import { NavLink } from "react-router";
import { usePendingApprovals, useThreads } from "../api/conversations";
import { useVersion } from "../api/version";
import type { Agent } from "../domain/agent";
import { findThreadsOfAgent, hasNews } from "../domain/conversation";
import { isPhone } from "../domain/phone";
import { ROUTES } from "../routes";
import { AgentLink } from "./AgentLink";
import { AgentMenu } from "./AgentMenu";
import { PlanUsage } from "./PlanUsage";
import { SHORTCUTS } from "../shared/shortcuts";

const SECTIONS: { label: string; path: string; Icon: LucideIcon }[] = [
  { label: "Scheduled", path: ROUTES.schedules, Icon: Clock },
  { label: "Library", path: ROUTES.library, Icon: FolderOpen },
  { label: "Plugins", path: ROUTES.plugins, Icon: Puzzle },
  { label: "Activity", path: ROUTES.activity, Icon: Activity },
  { label: "Settings", path: ROUTES.settings, Icon: Settings2 },
];

export function Sidebar({ agents, onSearch }: { agents: Agent[]; onSearch: () => void }) {
  const { data: threads = [] } = useThreads();
  const { data: approvals = [] } = usePendingApprovals();
  const newer = useVersion().data?.newer;
  const [showsHidden, setShowsHidden] = useState(false);
  const [error, setError] = useState<Error>();

  const isWaitingForUser = (agent: Agent) => {
    const agentThreads = findThreadsOfAgent(threads, agent.id);
    return approvals.some((approval) => agentThreads.some((thread) => thread.id === approval.thread_id));
  };
  // Um agente oculto que espera a pessoa volta para a lista.
  const hidden = agents.filter((agent) => agent.hidden && !isWaitingForUser(agent));
  const listed = agents.filter((agent) => !hidden.includes(agent));

  function renderAgent(agent: Agent) {
    const latestThread = findThreadsOfAgent(threads, agent.id)[0];
    const isUnread = hasNews(latestThread, agent.seen_at);
    const newTaskFrom = isUnread && latestThread?.busy ? agents.find(({ id }) => id === latestThread.task_from)?.name : undefined;
    return (
      <li key={agent.id} className="group relative">
        <AgentLink agent={agent} latestThread={latestThread} isWaitingForUser={isWaitingForUser(agent)} isUnread={isUnread} newTaskFrom={newTaskFrom} />
        <div className="absolute top-1.5 right-2 text-ink-muted opacity-0 group-focus-within:opacity-100 group-hover:opacity-100 max-md:hidden pointer-coarse:opacity-100">
          <AgentMenu agent={agent} hasThreads={latestThread !== undefined} isUnread={isUnread} onError={setError} />
        </div>
      </li>
    );
  }

  return (
    <nav aria-label="Main" className="flex w-16 shrink-0 flex-col pr-1 md:w-60">
      <div className="flex h-12 shrink-0 items-center justify-center px-3 text-detail font-medium text-ink-muted md:justify-between">
        <h2 className="max-md:sr-only">Agents</h2>
        {!isPhone() && <span className="flex items-center md:gap-1">
          <button type="button" onClick={onSearch} aria-label="Search" title={`Search (${SHORTCUTS.search})`} className="rounded-small p-1 hover:text-ink">
            <Search size={17} aria-hidden="true" />
          </button>
          <NavLink to={ROUTES.newAgent} aria-label="New agent" className="rounded-small p-1 hover:text-ink">
            <Plus size={18} aria-hidden="true" />
          </NavLink>
        </span>}
      </div>

      {/* Só os agentes rolam: com um time grande, o menu de baixo continua à vista. */}
      <div className="min-h-0 flex-1 overflow-y-auto">
        <ul className="flex flex-col gap-1">{listed.map(renderAgent)}</ul>
        {hidden.length > 0 && (
          <>
            <button type="button" aria-expanded={showsHidden} onClick={() => setShowsHidden(!showsHidden)} className="mt-1 flex h-9 shrink-0 items-center gap-2 px-3 text-detail font-medium text-ink-muted hover:text-ink max-md:justify-center">
              <ChevronRight size={15} aria-hidden="true" className={`shrink-0 ${showsHidden ? "rotate-90" : ""}`} />
              <span className="max-md:sr-only">Hidden ({hidden.length})</span>
            </button>
            {showsHidden && <ul className="flex flex-col gap-1">{hidden.map(renderAgent)}</ul>}
          </>
        )}
        {error && (
          <p role="alert" className="px-3 py-2 text-label text-danger">
            {error.message}
          </p>
        )}

      </div>

      {!isPhone() && <ul className="flex shrink-0 flex-col gap-0.5 pt-4">
        {newer && (
          <li>
            <a href={newer.url} target="_blank" rel="noreferrer" className="relative mb-2 flex items-center gap-3.5 rounded-field border border-line bg-card px-3 py-2.5 hover:bg-selected max-md:justify-center">
              <Download size={20} aria-hidden="true" className="shrink-0 text-news" />
              <span className="min-w-0 flex-1 max-md:sr-only">
                <span className="block font-medium text-ink">New version</span>{" "}
                <span className="block text-label text-ink-muted">Download {newer.version}</span>
              </span>
              <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-news max-md:absolute max-md:top-1.5 max-md:right-3" />
            </a>
          </li>
        )}
        {SECTIONS.map(({ label, path, Icon }) => (
          <PlanUsage key={path} isEnabled={path === ROUTES.activity}>
            <NavLink
              to={path}
              className={({ isActive }) =>
                `flex h-10 items-center gap-3.5 rounded-field px-3 max-md:justify-center ${isActive ? "bg-selected font-medium text-ink" : "text-ink-muted hover:text-ink"}`
              }
            >
              <Icon size={20} aria-hidden="true" className="shrink-0" />
              <span className="max-md:sr-only">{label}</span>
            </NavLink>
          </PlanUsage>
        ))}
      </ul>}
    </nav>
  );
}
