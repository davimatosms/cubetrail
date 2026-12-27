import { Check, ChevronRight, Circle, CircleDot, X } from "lucide-react";
import { useState } from "react";
import type { Todo } from "../../domain/conversation";

const STEP_ICONS = {
  pending: { Icon: Circle, label: "To do" },
  in_progress: { Icon: CircleDot, label: "In progress" },
  done: { Icon: Check, label: "Done" },
};

interface TaskStepsProps {
  todos: Todo[];
  isBusy: boolean;
  onDismiss: () => void;
}

/** Passos do trabalho longo, acima do campo de texto. Some quando todos terminam, e com o agente parado pode ser dispensada. */
export function TaskSteps({ todos, isBusy, onDismiss }: TaskStepsProps) {
  const [isOpen, setIsOpen] = useState(true);
  const done = todos.filter(({ status }) => status === "done").length;
  if (done === todos.length) return null;

  return (
    <section aria-label="Steps" className="mx-4 mt-2 max-h-56 overflow-y-auto rounded-card border border-line px-2 py-1.5 text-detail">
      <div className="flex items-center">
        <button type="button" aria-expanded={isOpen} onClick={() => setIsOpen(!isOpen)} className="flex flex-1 items-center gap-1.5 rounded-small px-2 py-1 text-label text-ink-muted hover:text-ink">
          <ChevronRight size={14} aria-hidden="true" className={isOpen ? "rotate-90" : ""} />
          {isBusy ? `${done} of ${todos.length} steps done` : `Stopped with ${done} of ${todos.length} steps done`}
        </button>
        {!isBusy && (
          <button type="button" aria-label="Dismiss steps" title="Dismiss steps" onClick={onDismiss} className="rounded-small px-2 py-1 text-ink-muted hover:text-ink">
            <X size={14} aria-hidden="true" />
          </button>
        )}
      </div>
      {isOpen && (
        <ol>
          {todos.map(({ text, status: saved }, index) => {
            // Sem ninguém trabalhando, o passo que ficou pela metade é um passo por fazer.
            const status = saved === "in_progress" && !isBusy ? "pending" : saved;
            const { Icon, label } = STEP_ICONS[status];
            return (
              <li key={index} className={`flex items-start gap-2 px-2 py-1 ${status === "in_progress" ? "" : "text-ink-muted"}`}>
                <Icon size={14} aria-hidden="true" className="mt-0.5 shrink-0" />
                <span className="sr-only">{label}:</span>
                <span className={`wrap-anywhere ${status === "done" ? "line-through" : ""}`}>{text}</span>
              </li>
            );
          })}
        </ol>
      )}
    </section>
  );
}
