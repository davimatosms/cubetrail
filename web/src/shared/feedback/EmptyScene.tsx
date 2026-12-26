import type { ReactNode } from "react";
import type { Agent } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { Penguin3D } from "../penguin3d/Penguin3D";

interface EmptySceneProps {
  /** Sem ele, a tela já tem outro pinguim em cena. */
  penguin?: { look: Pick<Agent, "color" | "accessory">; state: AgentState; height?: number };
  title: string;
  /** O que aparece aqui e como começar. */
  children: ReactNode;
  action?: ReactNode;
}

/** Parte de uma tela que ainda não tem nada. Para a tela inteira, use `EmptyState`. */
export function EmptyScene({ penguin, title, children, action }: EmptySceneProps) {
  return (
    <section aria-label={title} className="flex flex-col items-center px-4 py-6 text-center">
      {penguin && <Penguin3D agent={penguin.look} state={penguin.state} height={penguin.height ?? 230} />}
      <h2 className="mt-2 text-section font-semibold wrap-anywhere">{title}</h2>
      <p className="mt-1.5 max-w-md text-ink-muted">{children}</p>
      {action && <div className="mt-5">{action}</div>}
    </section>
  );
}
