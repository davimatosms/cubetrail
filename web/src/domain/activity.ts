export type ActivityKind = "answer" | "event" | "approval" | "schedule";

export interface Activity {
  id: string;
  kind: ActivityKind;
  agent_id: string;
  thread_id: string;
  text: string;
  /** Da mensagem, da aprovação ou da execução, conforme o tipo. */
  status: string;
  at: string;
}

const APPROVAL_OUTCOMES: Record<string, string> = { approved: "You approved", rejected: "You rejected", expired: "Expired without an answer" };
const SCHEDULE_OUTCOMES: Record<string, string> = {
  running: "Started the scheduled task",
  waiting_approval: "Scheduled task waiting for you",
  done: "Finished the scheduled task",
  failed: "Scheduled task failed",
  interrupted: "Scheduled task interrupted",
};

export function describeActivity({ kind, status, text }: Activity): string {
  if (kind === "approval") return `${APPROVAL_OUTCOMES[status] ?? "Request"}: ${text}`;
  if (kind === "schedule") return `${SCHEDULE_OUTCOMES[status] ?? "Scheduled task"}: ${text}`;
  return kind === "answer" ? removeMarkdown(text) : text;
}

/** O histórico mostra uma linha, então as marcas de formatação só atrapalham. */
function removeMarkdown(text: string): string {
  return text
    .replace(/```\w*/g, "")
    .replace(/^\s*(?:#{1,6}|[-*>]|\d+\.)\s+/gm, "")
    .replace(/[*`]+/g, "")
    .replace(/\s+/g, " ")
    .trim();
}
