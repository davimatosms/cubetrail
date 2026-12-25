import type { ToolCall } from "./conversation";
import { getFileName } from "./fileChange";

/** O que a ferramenta fez, em inglês. Recebe o alvo quando existe um. */
const DESCRIPTIONS: Record<string, (target: string) => string> = {
  fs_read: (target) => `Read ${target}`,
  fs_list: (target) => `Listed ${target || "the project folder"}`,
  fs_search: (target) => `Searched for ${target}`,
  fs_write: (target) => `Wrote ${target}`,
  fs_edit: (target) => `Changed ${target}`,
  file_show: (target) => `Showed ${target}`,
  page_save: () => "Saved a page in the library",
  page_read: () => "Read the pages",
  shell_exec: (target) => `Ran ${target}`,
  shell_output: () => "Checked a background command",
  shell_stop: () => "Stopped a background command",
  agent_ask: (target) => `Asked ${target || "a colleague"}`,
  schedule_create: () => "Scheduled a task",
  skill_save: () => "Saved a skill",
  skill_use: () => "Read a skill",
  subtasks_run: () => "Split the work into parts",
  subtask_apply: () => "Applied the changes of a part",
  ask_user: () => "Asked you a question",
  plan_submit: () => "Presented a plan",
  web_read: (target) => `Read ${target}`,
  web_search: (target) => `Searched the web for ${target}`,
  browser_open: (target) => `Opened ${target} in the browser`,
  browser_read: () => "Read the page in the browser",
  browser_click: () => "Clicked in the browser",
  browser_type: () => "Typed in the browser",
  browser_photo: () => "Took a picture of the page",
  browser_hand_over: () => "Let you use the browser",
  git_status: () => "Checked the Git status",
  git_diff: () => "Checked the Git changes",
  git_commit: () => "Made a commit",
  git_push: () => "Pushed the commits",
  memory_save: () => "Saved to memory",
  memory_forget: () => "Removed a note from memory",
};

/** Detalhes internos: carregar uma ferramenta e atualizar os passos, que têm lugar próprio na tela. */
const HIDDEN_TOOLS = new Set(["load_tool", "todo_write"]);

export function isVisibleTool(call: ToolCall): boolean {
  return !HIDDEN_TOOLS.has(call.name);
}

export function describeToolCall(call: ToolCall): string {
  const describe = DESCRIPTIONS[call.name];
  if (describe) return describe(findTarget(call.arguments));
  // Ferramentas de apps chegam como "app__ferramenta".
  const [app, tool] = call.name.split("__");
  return tool ? `Used ${tool} in ${app}` : `Used ${call.name}`;
}

function findTarget(args: unknown): string {
  if (typeof args !== "object" || args === null) return "";
  const { path, command, pattern, agent, url, query } = args as Record<string, unknown>;
  if (typeof path === "string") return getFileName(path);
  if (typeof command === "string") return command;
  if (typeof url === "string") return URL.canParse(url) ? new URL(url).hostname : "a page";
  if (typeof query === "string") return `“${query}”`;
  if (typeof agent === "string") return `@${agent.replace(/^@/, "")}`;
  return typeof pattern === "string" ? `“${pattern}”` : "";
}
