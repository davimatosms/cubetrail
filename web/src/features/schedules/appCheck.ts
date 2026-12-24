import type { Trigger } from "../../domain/schedule";

type AppTrigger = Extract<Trigger, { kind: "app" }>;

/** O que a pessoa preenche. No GitHub, o repositório substitui as opções em JSON. */
export interface AppCheck {
  connectionId: string;
  tool: string;
  repository: string;
  options: string;
}

export const EMPTY_APP_CHECK: AppCheck = { connectionId: "", tool: "", repository: "", options: "" };

export const GITHUB_EVENTS: Record<string, string> = { list_pull_requests: "Pull requests", list_issues: "Issues", list_commits: "Commits" };

export function parseAppCheck({ connection_id, tool, arguments: options }: AppTrigger): AppCheck {
  const { owner, repo, ...others } = options;
  const isRepository = tool in GITHUB_EVENTS && typeof owner === "string" && typeof repo === "string" && Object.keys(others).length === 0;
  return { connectionId: connection_id, tool, repository: isRepository ? `${owner}/${repo}` : "", options: isRepository ? "" : JSON.stringify(options) };
}

/** Devolve nulo enquanto falta alguma coisa. */
export function buildAppTrigger({ connectionId, tool, repository, options }: AppCheck): AppTrigger | null {
  if (!connectionId || !tool) return null;
  const build = (values: Record<string, unknown>): AppTrigger => ({ kind: "app", connection_id: connectionId, tool, arguments: values });
  if (tool in GITHUB_EVENTS && !options) {
    const [, owner, repo] = /^([\w.-]+)\/([\w.-]+)$/.exec(repository.trim()) ?? [];
    return owner && repo ? build({ owner, repo }) : null;
  }
  try {
    const values: unknown = JSON.parse(options.trim() || "{}");
    return typeof values === "object" && values !== null && !Array.isArray(values) ? build(values as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}
