import type { ToolCall } from "./conversation";
import { getFileName } from "./fileChange";

/** O que a ferramenta fez, em português. Recebe o alvo quando existe um. */
const DESCRIPTIONS: Record<string, (target: string) => string> = {
  fs_read: (target) => `Leu ${target}`,
  fs_list: (target) => `Listou ${target || "a pasta do projeto"}`,
  fs_search: (target) => `Procurou ${target}`,
  fs_write: (target) => `Escreveu ${target}`,
  fs_edit: (target) => `Alterou ${target}`,
  shell_exec: (target) => `Rodou ${target}`,
  git_status: () => "Viu o estado do Git",
  git_diff: () => "Viu as alterações do Git",
  git_commit: () => "Fez um commit",
  git_push: () => "Enviou os commits",
  memory_save: () => "Guardou na memória",
};

/** Carregar uma ferramenta é um detalhe interno, que não interessa a quem conversa. */
const HIDDEN_TOOLS = new Set(["load_tool"]);

export function isVisibleTool(call: ToolCall): boolean {
  return !HIDDEN_TOOLS.has(call.name);
}

export function describeToolCall(call: ToolCall): string {
  const describe = DESCRIPTIONS[call.name];
  if (describe) return describe(findTarget(call.arguments));
  // Ferramentas de apps chegam como "app__ferramenta".
  const [app, tool] = call.name.split("__");
  return tool ? `Usou ${tool} em ${app}` : `Usou ${call.name}`;
}

function findTarget(args: unknown): string {
  if (typeof args !== "object" || args === null) return "";
  const { path, command, pattern } = args as Record<string, unknown>;
  if (typeof path === "string") return getFileName(path);
  if (typeof command === "string") return command;
  return typeof pattern === "string" ? `“${pattern}”` : "";
}
