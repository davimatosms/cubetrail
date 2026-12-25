import { Activity, Clock, Download, FolderOpen, Plus, Puzzle, Search, Settings2, type LucideIcon } from "lucide-react";
import { NavLink } from "react-router";
import { usePendingApprovals, useThreads } from "../api/conversations";
import { useVersion } from "../api/version";
import type { Agent } from "../domain/agent";
import { findThreadsOfAgent } from "../domain/conversation";
import { ROUTES } from "../routes";
import { AgentLink } from "./AgentLink";
import { SHORTCUTS } from "./useShortcuts";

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

  return (
    <nav aria-label="Main" className="flex w-16 shrink-0 flex-col overflow-y-auto pr-1 md:w-60">
      <div className="flex h-12 items-center justify-center px-3 text-[13px] font-medium text-ink-muted md:justify-between">
        <h2 className="max-md:sr-only">Agents</h2>
        <span className="flex items-center md:gap-1">
          <button type="button" onClick={onSearch} aria-label="Search" title={`Search (${SHORTCUTS.search})`} className="rounded-md p-1 hover:text-ink">
            <Search size={17} aria-hidden="true" />
          </button>
          <NavLink to={ROUTES.newAgent} aria-label="New agent" className="rounded-md p-1 hover:text-ink">
            <Plus size={18} aria-hidden="true" />
          </NavLink>
        </span>
      </div>

      <ul className="flex flex-col gap-1">
        {agents.map((agent) => {
          const agentThreads = findThreadsOfAgent(threads, agent.id);
          const isWaitingForUser = approvals.some((approval) => agentThreads.some((thread) => thread.id === approval.thread_id));
          return (
            <li key={agent.id}>
              <AgentLink agent={agent} latestThread={agentThreads[0]} isWaitingForUser={isWaitingForUser} />
            </li>
          );
        })}
      </ul>

      <ul className="mt-auto flex flex-col gap-0.5 pt-4">
        {newer && (
          <li>
            <a href={newer.url} target="_blank" rel="noreferrer" className="flex h-10 items-center gap-3.5 rounded-xl px-3 font-medium text-ink hover:bg-selected max-md:justify-center">
              <Download size={20} aria-hidden="true" className="shrink-0" />
              <span className="max-md:sr-only">Get version {newer.version}</span>
            </a>
          </li>
        )}
        {SECTIONS.map(({ label, path, Icon }) => (
          <li key={path}>
            <NavLink
              to={path}
              className={({ isActive }) =>
                `flex h-10 items-center gap-3.5 rounded-xl px-3 max-md:justify-center ${isActive ? "bg-selected font-medium text-ink" : "text-ink-muted hover:text-ink"}`
              }
            >
              <Icon size={20} aria-hidden="true" className="shrink-0" />
              <span className="max-md:sr-only">{label}</span>
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  );
}
