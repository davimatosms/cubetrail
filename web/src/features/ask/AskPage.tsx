import { ArrowUp, Check, ChevronDown } from "lucide-react";
import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { useAgents } from "../../api/conversations";
import { useCurrentProject } from "../../api/projects";
import { useSettings } from "../../api/settings";
import { useSendMessage } from "../../api/useSendMessage";
import type { Agent } from "../../domain/agent";
import { findProjectName } from "../../domain/project";
import { buildThreadPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { Button } from "../../shared/ui/Button";
import { DictationButton } from "../conversation/DictationButton";
import { DictationLine } from "../conversation/DictationLine";
import { useDictatedDraft } from "../conversation/useDictatedDraft";
import "./ask.css";
import { tellAskWindow, useAskWindow } from "./useAskWindow";

/** Quanto o aviso de enviado fica na tela. */
const SENT_TIME = 4_000;

interface Sent {
  agent: Agent;
  path: string;
}

/** O campo que o atalho do Mac abre por cima de qualquer app. */
export function AskPage() {
  const { data: settings } = useSettings();
  const { data: agents = [] } = useAgents();
  const [agentId, setAgentId] = useState("");
  const [sent, setSent] = useState<Sent | null>(null);
  const agent = agents.find(({ id }) => id === agentId) ?? agents[0];

  const shortcut = settings?.onboarding_done && settings.shortcut_on && agent ? settings.shortcut : "";
  useEffect(() => {
    if (settings) tellAskWindow({ shortcut });
  }, [settings, shortcut]);
  useEffect(() => {
    document.documentElement.dataset.animations = (settings?.animations ?? true) ? "on" : "off";
  }, [settings?.animations]);

  useAskWindow(() => setSent(null));

  return (
    <main
      className="ask h-dvh px-15 pt-30"
      onPointerDown={(event) => event.target === event.currentTarget && tellAskWindow({ close: true })}
      onKeyDown={(event) => event.key === "Escape" && tellAskWindow({ close: true })}
    >
      {sent ? (
        <SentNotice sent={sent} hasIsland={settings?.island ?? false} />
      ) : (
        agent && <AskField agents={agents} agent={agent} onChooseAgent={setAgentId} onSent={(path) => setSent({ agent, path })} />
      )}
    </main>
  );
}

interface AskFieldProps {
  agents: Agent[];
  agent: Agent;
  onChooseAgent: (id: string) => void;
  onSent: (path: string) => void;
}

function AskField({ agents, agent, onChooseAgent, onSent }: AskFieldProps) {
  const project = useCurrentProject();
  const [draft, setDraft] = useState("");
  const [isSending, setIsSending] = useState(false);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const { dictation, startDictation } = useDictatedDraft(draft, setDraft, inputRef);
  const { sendMessage, error } = useSendMessage(agent.id, undefined, false, (thread) => onSent(buildThreadPath(agent.id, thread.id)));
  const canSend = draft.trim() !== "" && !isSending && project?.valid === true;

  useEffect(() => inputRef.current?.focus(), []);
  useAskWindow(() => inputRef.current?.focus());

  async function send() {
    if (!canSend) return;
    dictation.cancel();
    setIsSending(true);
    await sendMessage(draft.trim(), []);
    setIsSending(false);
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === "Escape" && dictation.isOn) {
      event.stopPropagation(); // O primeiro Esc só para de ouvir.
      dictation.finish();
    }
    // Durante a composição de acentos, Enter confirma a letra e não a mensagem.
    if (event.target !== inputRef.current || event.key !== "Enter" || event.shiftKey || event.nativeEvent.isComposing) return;
    event.preventDefault();
    void send();
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    void send();
  }

  return (
    <form aria-label="Ask your agents" onSubmit={handleSubmit} onKeyDown={handleKeyDown}>
      <div className="rounded-large border border-line bg-panel p-3.5 shadow-float">
        <DictationLine dictation={dictation} onStart={startDictation} />
        <textarea
          ref={inputRef}
          value={draft}
          onChange={(event) => {
            dictation.cancel(); // Quem digita assume o texto.
            setDraft(event.target.value);
          }}
          rows={1}
          aria-label="Your request"
          placeholder="Ask your agents"
          className="field-sizing-content max-h-40 min-h-12 w-full resize-none bg-transparent px-2 pt-1.5 pb-3 text-section outline-none placeholder:text-ink-muted"
        />
        <div className="flex items-center gap-3">
          <label className="relative flex h-9 min-w-0 items-center gap-2 rounded-full bg-control pr-3 pl-1.5 font-medium hover:bg-line has-focus-visible:outline-2 has-focus-visible:outline-focus">
            <AgentAvatar agent={agent} size={24} />
            <span aria-hidden="true" className="truncate">
              {agent.name}
            </span>
            <ChevronDown size={15} aria-hidden="true" className="shrink-0 text-ink-muted" />
            {/* A lista do sistema pode passar da borda desta janela, que é pequena. */}
            <select aria-label="Agent" value={agent.id} onChange={(event) => onChooseAgent(event.target.value)} className="absolute inset-0 w-full opacity-0">
              {agents.map(({ id, name }) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </select>
          </label>
          {project && <span className={`min-w-0 flex-1 truncate text-detail ${project.valid ? "text-ink-muted" : "text-attention"}`}>{project.valid ? `in ${findProjectName(project)}` : `The folder of ${findProjectName(project)} was not found`}</span>}
          <span className="ml-auto flex shrink-0 gap-1">
            <DictationButton dictation={dictation} onStart={startDictation} />
            <button type="submit" disabled={!canSend} aria-label="Send" className="grid size-9 place-items-center rounded-full bg-ink text-canvas">
              <ArrowUp size={18} aria-hidden="true" />
            </button>
          </span>
        </div>
      </div>
      {error !== null && (
        <div className="mt-3">
          <ErrorNotice error={error} />
        </div>
      )}
      <p aria-hidden="true" className="mx-auto mt-3 flex w-fit gap-4 rounded-full bg-panel px-4 py-1.5 text-detail text-ink-muted">
        <span>↩ Send</span>
        <span>esc Close</span>
      </p>
    </form>
  );
}

function SentNotice({ sent: { agent, path }, hasIsland }: { sent: Sent; hasIsland: boolean }) {
  const buttonRef = useRef<HTMLButtonElement>(null);
  const [isHovered, setIsHovered] = useState(false);
  useEffect(() => buttonRef.current?.focus(), []); // O campo sumiu, e o Esc precisa continuar valendo.
  useEffect(() => {
    if (isHovered) return;
    const timer = setTimeout(() => tellAskWindow({ close: true }), SENT_TIME);
    return () => clearTimeout(timer);
  }, [isHovered]);

  return (
    <div onPointerEnter={() => setIsHovered(true)} onPointerLeave={() => setIsHovered(false)} className="flex items-center gap-3.5 rounded-large border border-line bg-panel px-5 py-4 shadow-float">
      <AgentAvatar agent={agent} size={40} />
      <div role="status" className="min-w-0 flex-1">
        <p className="flex items-center gap-1.5 font-semibold">
          <Check size={16} aria-hidden="true" className="shrink-0" />
          <span className="truncate">Sent to {agent.name}</span>
        </p>
        <p className="text-detail text-ink-muted">{hasIsland ? "Follow it at the top of the screen" : "The answer comes in a new conversation"}</p>
      </div>
      <Button ref={buttonRef} variant="secondary" onClick={() => tellAskWindow({ open: path })}>
        Open conversation
      </Button>
    </div>
  );
}
