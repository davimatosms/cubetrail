import type { Agent } from "../../domain/agent";
import { findSuggestions } from "../../domain/suggestions";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";

interface NewConversationProps {
  agent: Agent;
  /** Só preenche o campo. Quem envia é a pessoa. */
  onSuggest: (prompt: string) => void;
}

export function NewConversation({ agent, onSuggest }: NewConversationProps) {
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center overflow-y-auto px-6 py-4 text-center">
      {/* `my-auto` centraliza sem cortar o topo quando a janela é baixa. */}
      <div className="my-auto flex w-full flex-col items-center">
        <Penguin3D agent={agent} state="waiting" height={260} />
        <h1 className="mt-1 text-2xl font-semibold wrap-anywhere">Hi, I'm {agent.name}</h1>
        {agent.role && <p className="mt-1 text-ink-muted wrap-anywhere">{agent.role}</p>}
        <p className="mt-1 text-ink-muted">What are we going to do?</p>
        <ul aria-label="Suggestions" className="mt-7 grid w-full max-w-[732px] gap-3 sm:grid-cols-3">
          {findSuggestions(agent).map(({ title, hint, prompt }) => (
            <li key={title}>
              <button type="button" onClick={() => onSuggest(prompt)} className="flex h-full w-full flex-col rounded-[18px] border border-line bg-card p-4 text-left hover:bg-selected">
                <span className="font-semibold">{title}</span>
                <span className="mt-1 text-[13px] text-ink-muted">{hint}</span>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
