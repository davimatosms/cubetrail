import { useSubtasks } from "../../api/subtasks";
import { ToolActivityLine } from "./ToolActivityLine";

const LINE_STATUS = { running: "running", done: "complete", failed: "failed" } as const;

/** Partes do trabalho feitas ao mesmo tempo. Somem quando todas terminam, e o relatório fica na conversa. */
export function Subtasks({ threadId }: { threadId: string }) {
  const { data: subtasks = [] } = useSubtasks(threadId);
  if (subtasks.length === 0) return null;

  return (
    <section aria-label="Parts in progress" className="mx-4 mt-2 rounded-card border border-line px-2 py-1.5 text-detail">
      <p className="px-2 py-1 text-label text-ink-muted">Working on {subtasks.length} {subtasks.length === 1 ? "part" : "parts at the same time"}</p>
      <ul>
        {subtasks.map(({ id, title, status }) => (
          <li key={id} className="py-1">
            <ToolActivityLine text={title} status={LINE_STATUS[status]} />
          </li>
        ))}
      </ul>
    </section>
  );
}
