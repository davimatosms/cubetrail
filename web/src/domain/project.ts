export interface Project {
  id: string;
  current: boolean;
  dir: string;
  /** Falso quando a pasta sumiu ou não pode ser usada. */
  valid: boolean;
  reason?: string;
  git: boolean;
  branch?: string;
  /** Arquivos como AGENTS.md, que os agentes seguem. */
  rules_files?: string[];
}

export function describeRules({ rules_files }: Pick<Project, "rules_files">): string {
  return rules_files?.length ? `Agents follow ${rules_files.join(", ")}` : "Add an AGENTS.md or CLAUDE.md to tell agents how to work here.";
}

export function findProjectName({ dir }: Pick<Project, "dir">): string {
  return dir.split(/[\\/]/).findLast(Boolean) ?? dir;
}

/** O caminho com ~ no lugar da pasta da pessoa. */
export function shortenPath(dir: string): string {
  return dir.replace(/^\/(Users|home)\/[^/]+(?=\/|$)/, "~");
}

export function describeFolder({ valid, reason, git, branch }: Project): string {
  if (!valid) return reason ?? "Folder not found";
  if (!git) return "No Git";
  return branch ? `on branch ${branch}` : "Git project";
}
