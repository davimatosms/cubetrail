import { useLocation } from "react-router";
import type { Agent } from "../../domain/agent";
import { findSuggestions } from "../../domain/suggestions";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";
import { SoloCamp } from "../../shared/penguin3d/SoloCamp";

interface NewConversationProps {
  agent: Agent;
  /** Só preenche o campo. Quem envia é a pessoa. */
  onSuggest: (prompt: string) => void;
}

export function NewConversation({ agent, onSuggest }: NewConversationProps) {
  const isFirstAgent = (useLocation().state as { isFirstAgent?: boolean } | null)?.isFirstAgent ?? false;
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center overflow-y-auto px-6 py-4 text-center">
      {/* `my-auto` centraliza sem cortar o topo quando a janela é baixa. */}
      <div className="my-auto flex w-full flex-col items-center">
        {isFirstAgent ? <Arrival agent={agent} /> : <Greeting agent={agent} />}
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

function Greeting({ agent }: { agent: Agent }) {
  return (
    <>
      <Penguin3D agent={agent} state="waiting" height={260} />
      <h1 className="mt-1 text-2xl font-semibold wrap-anywhere">Hi, I'm {agent.name}</h1>
      {agent.role && <p className="mt-1 text-ink-muted wrap-anywhere">{agent.role}</p>}
      <p className="mt-1 text-ink-muted">What are we going to do?</p>
    </>
  );
}

/** Logo depois do primeiro uso: o agente que a pessoa criou chega ao acampamento. */
function Arrival({ agent }: { agent: Agent }) {
  return (
    <>
      <div className="w-full max-w-[720px]">
        <SoloCamp agent={agent} state="done" isArriving />
      </div>
      <h1 className="mt-6 text-[26px] leading-tight font-semibold wrap-anywhere">{agent.name} is here</h1>
      <p className="mt-1 text-ink-muted">Your first agent is ready. Try one of these, or ask anything.</p>
    </>
  );
}
