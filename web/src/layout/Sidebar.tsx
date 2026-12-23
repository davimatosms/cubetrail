import { Activity, Clock, Plus, Puzzle, Settings2, type LucideIcon } from "lucide-react";
import { NavLink } from "react-router";
import { usePendingApprovals, useThreads } from "../api/conversations";
import type { Agent } from "../domain/agent";
import { findThreadsOfAgent } from "../domain/conversation";
import { ROUTES } from "../routes";
import { AgentLink } from "./AgentLink";

const SECTIONS: { label: string; path: string; Icon: LucideIcon }[] = [
  { label: "Agendadas", path: ROUTES.schedules, Icon: Clock },
  { label: "Plugins", path: ROUTES.plugins, Icon: Puzzle },
  { label: "Atividade", path: ROUTES.activity, Icon: Activity },
  { label: "Configurações", path: ROUTES.settings, Icon: Settings2 },
];

export function Sidebar({ agents }: { agents: Agent[] }) {
  const { data: threads = [] } = useThreads();
  const { data: approvals = [] } = usePendingApprovals();

  return (
    <nav aria-label="Principal" className="flex w-16 shrink-0 flex-col overflow-y-auto pr-1 md:w-60">
      <div className="flex h-12 items-center justify-center px-3 text-[13px] font-medium text-ink-muted md:justify-between">
        <h2 className="max-md:sr-only">Agentes</h2>
        <NavLink to={ROUTES.newAgent} aria-label="Novo agente" className="rounded-md p-1 hover:text-ink">
          <Plus size={18} aria-hidden="true" />
        </NavLink>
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
