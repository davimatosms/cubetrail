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

const APPROVAL_OUTCOMES: Record<string, string> = { approved: "Você aprovou", rejected: "Você recusou", expired: "Expirou sem resposta" };
const SCHEDULE_OUTCOMES: Record<string, string> = {
  running: "Começou a tarefa agendada",
  waiting_approval: "Tarefa agendada esperando você",
  done: "Terminou a tarefa agendada",
  failed: "Falhou na tarefa agendada",
  interrupted: "Tarefa agendada interrompida",
};

export function describeActivity({ kind, status, text }: Activity): string {
  if (kind === "approval") return `${APPROVAL_OUTCOMES[status] ?? "Pedido"}: ${text}`;
  if (kind === "schedule") return `${SCHEDULE_OUTCOMES[status] ?? "Tarefa agendada"}: ${text}`;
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
