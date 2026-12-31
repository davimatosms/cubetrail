import { Check, ChevronsUpDown, Folder, Plus } from "lucide-react";
import { useLocation, useNavigate } from "react-router";
import { usePendingApprovals, useThreads } from "../api/conversations";
import { useAddProject, useProjects, useSelectProject } from "../api/projects";
import type { Agent } from "../domain/agent";
import { describeFolder, findProjectName, shortenPath, type Project } from "../domain/project";
import { buildAgentPath } from "../routes";
import { Menu, MenuItem } from "../shared/ui/Menu";

/** O projeto que a pessoa está vendo. Os outros continuam trabalhando. */
export function ProjectSwitcher({ agents }: { agents: Agent[] }) {
  const { data: projects = [] } = useProjects();
  const { data: threads = [] } = useThreads();
  const { data: approvals = [] } = usePendingApprovals();
  const select = useSelectProject();
  const add = useAddProject();
  const navigate = useNavigate();
  const openAgentId = /^\/agents\/([^/]+)/.exec(useLocation().pathname)?.[1];
  const current = projects.find((project) => project.current);
  if (!current) return null;

  const countWaiting = ({ id }: Project) => approvals.filter((approval) => threads.some((thread) => thread.project_id === id && thread.id === approval.thread_id)).length;
  const isElsewhereWaiting = projects.some((project) => project !== current && countWaiting(project) > 0);

  /** A conversa aberta é do projeto anterior, então mostra a do mesmo agente no novo. */
  function leaveConversation() {
    if (openAgentId) void navigate(buildAgentPath(decodeURIComponent(openAgentId)));
  }

  function describe(project: Project): string {
    const waiting = countWaiting(project);
    if (waiting > 0) return `${waiting} waiting for you`;
    if (!project.valid) return describeFolder(project);
    const working = agents.find((agent) => threads.some((thread) => thread.project_id === project.id && thread.agent_id === agent.id && thread.busy));
    return working ? `${working.name} is working` : shortenPath(project.dir);
  }

  const error = select.error ?? add.error;
  return (
    <div className="mb-2 shrink-0">
      <Menu
        label={`Project ${findProjectName(current)}${isElsewhereWaiting ? ", another project is waiting for you" : ""}`}
        listClassName="w-80"
        triggerClassName="flex w-full items-center gap-2.5 rounded-card bg-card p-2 text-left hover:bg-selected aria-expanded:bg-selected max-md:justify-center"
        trigger={
          <>
            <FolderIcon />
            <ProjectText name={findProjectName(current)} detail={describeFolder(current)} isWarning={!current.valid} className="max-md:hidden" />
            {isElsewhereWaiting && <WaitingDot />}
            <ChevronsUpDown size={16} aria-hidden="true" className="shrink-0 text-ink-muted max-md:hidden" />
          </>
        }
      >
        {projects.map((project) => {
          const isWaiting = countWaiting(project) > 0;
          return (
            <MenuItem key={project.id} isCurrent={project.current} onSelect={() => !project.current && select.mutate(project.id, { onSuccess: leaveConversation })}>
              <FolderIcon />
              <ProjectText name={findProjectName(project)} detail={describe(project)} isWarning={isWaiting} />
              {project.current ? <Check size={17} aria-hidden="true" className="shrink-0" /> : isWaiting && <WaitingDot />}
            </MenuItem>
          );
        })}
        <div role="separator" className="mx-1 my-1.5 border-t border-line" />
        <MenuItem onSelect={() => !add.isPending && add.mutate(undefined, { onSuccess: (wasAdded) => wasAdded && leaveConversation() })}>
          <span className="grid size-8.5 shrink-0 place-items-center">
            <Plus size={18} aria-hidden="true" />
          </span>
          <span className="font-medium">Add project</span>
        </MenuItem>
      </Menu>
      {error && (
        <p role="alert" className="px-3 py-2 text-label text-danger">
          {error.message}
        </p>
      )}
    </div>
  );
}

function FolderIcon() {
  return (
    <span className="grid size-8.5 shrink-0 place-items-center rounded-small bg-control">
      <Folder size={17} aria-hidden="true" />
    </span>
  );
}

function WaitingDot() {
  return <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-attention" />;
}

function ProjectText({ name, detail, isWarning, className = "" }: { name: string; detail: string; isWarning: boolean; className?: string }) {
  return (
    <span className={`min-w-0 flex-1 ${className}`}>
      <span className="block truncate font-semibold">{name}</span>{" "}
      <span className={`block truncate text-detail ${isWarning ? "text-attention" : "text-ink-muted"}`}>{detail}</span>
    </span>
  );
}
