import { useRef } from "react";
import { useLocation } from "react-router";
import type { Agent } from "../../domain/agent";
import { findSuggestions, FIRST_SUGGESTIONS, type Suggestion } from "../../domain/suggestions";
import { isPhone } from "../../domain/phone";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";
import { WelcomeCamp } from "../../shared/penguin3d/WelcomeCamp";
import { ImportContext } from "./ImportContext";

/** Mais do que isto não cabe em uma fila. */
const ARRIVING_MAX = 6;

interface NewConversationProps {
  agent: Agent;
  agents: Agent[];
  /** Só preenche o campo. Quem envia é a pessoa. */
  onSuggest: (prompt: string) => void;
}

export function NewConversation({ agent, agents, onSuggest }: NewConversationProps) {
  const isFirstAgent = (useLocation().state as { isFirstAgent?: boolean } | null)?.isFirstAgent ?? false;
  if (isFirstAgent) return <Arrival agent={agent} agents={agents} onSuggest={onSuggest} />;
  return (
    <div className="flex min-h-0 flex-1 flex-col items-center overflow-y-auto px-6 py-4 text-center">
      {/* `my-auto` centraliza sem cortar o topo quando a janela é baixa. */}
      <div className="my-auto flex w-full flex-col items-center">
        <Penguin3D agent={agent} state="waiting" height={260} />
        <h1 className="mt-1 text-page font-semibold wrap-anywhere">Hi, I'm {agent.name}</h1>
        {agent.role && <p className="mt-1 text-ink-muted wrap-anywhere">{agent.role}</p>}
        <p className="mt-1 text-ink-muted">What are we going to do?</p>
        <Suggestions items={findSuggestions(agent)} onSuggest={onSuggest} />
        {!isPhone() && <ImportContext agent={agent} />}
      </div>
    </div>
  );
}

/** Logo depois do primeiro uso: a equipe que a pessoa escolheu chega ao acampamento. */
function Arrival({ agent, agents, onSuggest }: NewConversationProps) {
  const textRef = useRef<HTMLDivElement>(null);
  const isTeam = agents.length > 1;
  return (
    <>
      <div className="absolute inset-0 -z-10 overflow-hidden rounded-panel">
        <WelcomeCamp view="arrival" team={agents.slice(0, ARRIVING_MAX)} textRef={textRef} />
      </div>
      <div className="flex min-h-0 flex-1 flex-col items-center overflow-y-auto px-6 pb-4 text-center">
        <div ref={textRef} className="mt-auto flex w-full flex-col items-center">
          <h1 className="text-figure font-semibold tracking-tight wrap-anywhere">{isTeam ? "Your team is here" : `${agent.name} is here`}</h1>
          <p className="mt-1 text-title text-ink-night">{describeStart(agent, isTeam)}</p>
          <Suggestions items={FIRST_SUGGESTIONS} onSuggest={onSuggest} />
          <p className="mt-4 text-detail text-ink-muted">These only read your project. Nothing changes.</p>
          {!isPhone() && <ImportContext agent={agent} />}
        </div>
      </div>
    </>
  );
}

function describeStart({ slug, name }: Agent, isTeam: boolean): string {
  if (!isTeam) return "Your first agent is ready. Try one of these, or ask anything.";
  return slug === "architect" ? "Start with the Architect. It splits the work and calls the others." : `Start with the ${name}.`;
}

function Suggestions({ items, onSuggest }: { items: Suggestion[]; onSuggest: (prompt: string) => void }) {
  return (
    <ul aria-label="Suggestions" className="mt-7 grid w-full max-w-[732px] gap-3 sm:grid-cols-3">
      {items.map(({ title, hint, prompt }) => (
        <li key={title}>
          <button type="button" onClick={() => onSuggest(prompt)} className="flex h-full w-full flex-col rounded-card border border-line bg-card p-4 text-left hover:bg-selected">
            <span className="font-semibold">{title}</span>
            <span className="mt-1 text-detail text-ink-muted">{hint}</span>
          </button>
        </li>
      ))}
    </ul>
  );
}
