import { describeFrequency } from "./schedule";
import { revealHiddenCharacters, type FileChange } from "./fileChange";

export type ApprovalDecision = "approved" | "rejected";
export type ApprovalStatus = "pending" | "expired" | ApprovalDecision;

export interface Approval {
  id: string;
  thread_id: string;
  agent_id: string;
  tool_call_id: string;
  tool_name: string;
  title: string;
  /** Depende da ferramenta. Leia com describeApproval. */
  details: unknown;
  status: ApprovalStatus;
  /** Por que o revisor automático deixou a decisão para a pessoa. */
  concern?: string;
  created_at: string;
  /** "Permitir sempre" cria uma regra só para este pedido exato. */
  can_always_allow: boolean;
  /** O que a pessoa respondeu. */
  comment?: string;
}

export interface ApprovalFact {
  label: string;
  value: string;
  /** Texto que precisa ser lido como código: comandos, argumentos, caminhos. */
  isCode?: boolean;
}

export interface ApprovalDescription {
  question: string;
  facts: ApprovalFact[];
  files: FileChange[];
  /** Texto em Markdown que a pessoa revisa: um plano ou uma skill. */
  draft?: string;
  /** Textos que a pessoa pode mudar antes de enviar a um app, por nome. */
  editable?: Record<string, string>;
  /** Respostas sugeridas, quando o pedido é uma pergunta. */
  options?: string[];
  /** Tarefa agendada que passa a existir se a pessoa aprovar. */
  scheduleId?: string;
}

/** Transforma o pedido em uma pergunta e no que a pessoa precisa conferir antes de responder. */
export function describeApproval(approval: Approval): ApprovalDescription {
  const details = isRecord(approval.details) ? approval.details : {};
  const question = `Can I ${lowerFirst(approval.title)}?`;

  if (isFileChange(details)) return { question, facts: [], files: [details] };
  if (typeof details.question === "string" && Array.isArray(details.options)) {
    return { question: details.question, facts: [], files: [], options: details.options.map(String) };
  }
  if (typeof details.plan === "string") return { question, facts: [], files: [], draft: details.plan };
  if (isRecord(details.skill)) return { question, facts: [], files: [], draft: `**When to use it:** ${String(details.skill.description)}\n\n${String(details.skill.steps)}` };
  if (isRecord(details.schedule)) {
    const { id, title, prompt, cron, timezone } = details.schedule;
    return {
      question,
      facts: [
        { label: "Name", value: String(title) },
        { label: "When", value: `${upperFirst(describeFrequency(String(cron)))}, ${String(timezone).replaceAll("_", " ")} time` },
        { label: "What to do", value: String(prompt) },
      ],
      files: [],
      scheduleId: String(id),
    };
  }
  if (typeof details.app === "string" && isRecord(details.arguments)) return describeAppCall(question, details.app, String(details.tool), details.arguments);
  if (Array.isArray(details.files)) return describeFiles(question, details);

  const facts = Object.entries(details)
    .filter(([, value]) => value !== "" && value !== null && value !== false)
    .map(([key, value]) => ({ label: FACT_LABELS[key] ?? key, value: formatValue(value), isCode: true }));
  return { question, facts, files: [] };
}

const FACT_LABELS: Record<string, string> = {
  note: "Note",
  topic: "Topic",
  replaces: "Replaces",
  command: "Command",
  dir: "Folder",
  reason: "Why",
  unprotected: "Can read and change any file on this computer",
  background: "Keeps running until you or the agent stops it",
  path: "File",
  app: "App",
  tool: "Tool",
  arguments: "Data sent",
  remote: "Remote repository",
  url: "Address",
  element: "Where",
  fields: "What to type",
  site: "Site",
  query: "Search",
  engine: "Sent to",
  branch: "Branch",
  created: "New file",
  commits: "Commits",
  more: "There are more commits than these",
};

function describeAppCall(question: string, app: string, tool: string, args: Record<string, unknown>): ApprovalDescription {
  const entries = Object.entries(args);
  return {
    question,
    files: [],
    facts: [
      { label: "App", value: revealHiddenCharacters(app) },
      { label: "Tool", value: revealHiddenCharacters(tool), isCode: true },
      ...entries.map(([name, value]) => ({ label: `Data sent: ${revealHiddenCharacters(name)}`, value: value === "" ? "(empty)" : formatValue(value), isCode: true })),
    ],
    editable: Object.fromEntries(entries.filter((entry): entry is [string, string] => typeof entry[1] === "string")),
  };
}

/** Commit ou mudanças trazidas de uma parte do trabalho. */
function describeFiles(question: string, details: Record<string, unknown>): ApprovalDescription {
  const files = (details.files as unknown[]).filter(isRecord);
  const withoutDiff = files.filter((file) => !isFileChange(file)).map((file) => String(file.path));
  const facts: ApprovalFact[] = [];
  if (typeof details.branch === "string") facts.push({ label: "Branch", value: details.branch, isCode: true });
  if (typeof details.message === "string") facts.push({ label: "Message", value: details.message });
  if (withoutDiff.length > 0) facts.push({ label: "No comparison available", value: withoutDiff.join("\n"), isCode: true });
  return { question, facts, files: files.filter(isFileChange) };
}

function formatValue(value: unknown): string {
  if (typeof value === "string") return revealHiddenCharacters(value);
  if (value === true) return "yes";
  if (Array.isArray(value) && value.every((item) => typeof item === "string")) return revealHiddenCharacters(value.join("\n"));
  return revealHiddenCharacters(JSON.stringify(value, null, 2));
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isFileChange(value: Record<string, unknown>): value is Record<string, unknown> & FileChange {
  return typeof value.path === "string" && isRecord(value.diff) && Array.isArray(value.diff.lines);
}

function lowerFirst(text: string): string {
  return text.charAt(0).toLowerCase() + text.slice(1);
}

function upperFirst(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}
