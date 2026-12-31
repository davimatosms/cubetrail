import { ChevronRight } from "lucide-react";
import type { ToolActivity } from "../../domain/timeline";
import { ToolActivityLine } from "./ToolActivityLine";

/** O que o agente fez para dar uma resposta. Fechado, só conta os passos e avisa se algum falhou. */
export function AnswerSteps({ activities }: { activities: ToolActivity[] }) {
  const failed = activities.filter(({ status }) => status === "failed").length;
  return (
    // Aberta no fim da conversa, a lista ficaria abaixo do que está à vista.
    <details className="group/steps max-w-full text-detail text-ink-muted" onToggle={({ currentTarget }) => currentTarget.open && currentTarget.scrollIntoView({ block: "nearest" })}>
      <summary className="ml-4 flex w-fit cursor-pointer list-none items-center gap-1 rounded-small hover:text-ink">
        {activities.length} {activities.length === 1 ? "step" : "steps"}
        {failed > 0 && <span className="text-danger">· {failed} failed</span>}
        <ChevronRight size={16} aria-hidden="true" className="shrink-0 group-open/steps:rotate-90" />
      </summary>
      <ul className="mt-2.5 flex flex-col gap-2.5">
        {activities.map(({ id, text, status, output }) => (
          <li key={id} className="min-w-0">
            <ToolActivityLine text={text} status={status} output={output} />
          </li>
        ))}
      </ul>
    </details>
  );
}
