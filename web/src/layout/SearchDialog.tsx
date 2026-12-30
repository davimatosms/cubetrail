import { Search } from "lucide-react";
import { Fragment, useEffect, useRef, useState, type KeyboardEvent } from "react";
import { useNavigate } from "react-router";
import { useThreads } from "../api/conversations";
import { useFoundMessages } from "../api/search";
import type { Agent } from "../domain/agent";
import { buildResults, type SearchResult } from "../domain/search";
import { buildAgentPath, buildMessagePath, buildThreadPath } from "../routes";
import { EmptyScene } from "../shared/feedback/EmptyScene";
import { ErrorNotice } from "../shared/feedback/Notice";
import { AgentAvatar } from "../shared/penguin3d/AgentAvatar";
import { formatDay } from "../shared/time/formatActivityTime";
import { DialogFrame } from "../shared/ui/Dialog";
import { SHORTCUTS } from "../shared/shortcuts";

const GROUP_TITLES = { agent: "Agents", conversation: "Conversations", message: "Messages" };

export function SearchDialog({ agents, onClose }: { agents: Agent[]; onClose: () => void }) {
  const navigate = useNavigate();
  const [text, setText] = useState("");
  const [activeIndex, setActiveIndex] = useState(0);
  const activeRef = useRef<HTMLDivElement>(null);
  const { data: threads = [] } = useThreads();
  const { data: messages = [], error, isFetching } = useFoundMessages(text.trim());
  const results = buildResults(text, agents, threads, messages);
  // Continua vazia enquanto a próxima letra é buscada, para o pinguim não piscar.
  const [isEmpty, setIsEmpty] = useState(false);
  const isNowEmpty = results.length === 0 && !error && (isEmpty || !isFetching);
  if (isNowEmpty !== isEmpty) setIsEmpty(isNowEmpty);
  const active = results[Math.min(activeIndex, results.length - 1)];

  // Com chaves: o Chrome devolve uma promessa aqui, e o React a chamaria como limpeza.
  useEffect(() => {
    activeRef.current?.scrollIntoView({ block: "nearest" });
  }, [active?.id]);

  function open(result: SearchResult) {
    onClose();
    void navigate(buildResultPath(result));
  }

  function handleKeyDown(event: KeyboardEvent) {
    // Durante a composição de um acento, as teclas ainda são do teclado.
    if (event.nativeEvent.isComposing || results.length === 0) return;
    const current = active ? results.indexOf(active) : 0;
    if (event.key === "ArrowDown") setActiveIndex((current + 1) % results.length);
    else if (event.key === "ArrowUp") setActiveIndex((current - 1 + results.length) % results.length);
    else if (event.key === "Enter" && active) open(active);
    else return;
    event.preventDefault();
  }

  return (
    <DialogFrame
      aria-label="Search"
      onClose={onClose}
      onClick={(event) => event.target === event.currentTarget && onClose()}
      className="mx-auto mt-[min(7.5rem,10dvh)] w-[min(40rem,calc(100vw-1rem))] overflow-hidden rounded-panel"
    >
      <div className="flex max-h-[min(38rem,80dvh)] flex-col">
        <label className="flex shrink-0 items-center gap-3.5 border-b border-line px-6 py-5">
          <Search size={20} className="shrink-0 text-ink-muted" aria-hidden="true" />
          <input
            autoFocus
            role="combobox"
            aria-label="Search agents, conversations and messages"
            aria-expanded="true"
            aria-controls="search-results"
            aria-activedescendant={active?.id}
            placeholder="Search agents, conversations and messages"
            value={text}
            onChange={(event) => {
              setText(event.target.value);
              setActiveIndex(0);
            }}
            onKeyDown={handleKeyDown}
            className="min-w-0 flex-1 bg-transparent text-title outline-none placeholder:text-ink-muted"
          />
        </label>
        {error && (
          <div className="p-4">
            <ErrorNotice error={error} />
          </div>
        )}
        <div id="search-results" role="listbox" aria-label="Results" className={isEmpty ? "" : "min-h-0 flex-1 overflow-y-auto p-2"}>
          {results.map((result, index) => (
            <Fragment key={result.id}>
              {results[index - 1]?.kind !== result.kind && (
                <p role="presentation" className="px-4 pt-3 pb-2 text-label font-medium text-ink-muted">
                  {GROUP_TITLES[result.kind]}
                </p>
              )}
              <div
                ref={result === active ? activeRef : undefined}
                id={result.id}
                role="option"
                aria-selected={result === active}
                onMouseMove={() => setActiveIndex(index)}
                onClick={() => open(result)}
                className={`flex cursor-pointer items-center gap-3.5 rounded-field px-3 py-2.5 ${result === active ? "bg-selected" : ""}`}
              >
                <AgentAvatar agent={result.agent} size={36} />
                <ResultText result={result} />
              </div>
            </Fragment>
          ))}
        </div>
        <div role="status" className={isEmpty ? "min-h-0 overflow-y-auto" : "sr-only"}>
          {isEmpty ? (
            <EmptyScene penguin={{ look: { color: "teal", accessory: "glasses" }, state: "error", height: 170 }} title="Nothing found">
              Try fewer words, or the name of an agent.
            </EmptyScene>
          ) : (
            results.length > 0 && `${results.length} results`
          )}
        </div>
        <div aria-hidden="true" className="flex shrink-0 flex-wrap gap-x-5 gap-y-2 border-t border-line px-6 py-3.5 text-label text-ink-muted max-md:hidden">
          <Hint keys="↵" label="Open" />
          <Hint keys={SHORTCUTS.search} label="Search" />
          <Hint keys={SHORTCUTS.newThread} label="New conversation" />
          <Hint keys={SHORTCUTS.settings} label="Settings" />
        </div>
      </div>
    </DialogFrame>
  );
}

function ResultText({ result }: { result: SearchResult }) {
  const { title, note } = describeResult(result);
  return (
    <span className="min-w-0 flex-1">
      <span className="flex items-baseline justify-between gap-3">
        <span className="truncate text-body font-medium">{title}</span>
        {result.kind === "message" && <span className="shrink-0 text-label text-ink-muted">{formatDay(new Date(result.message.created_at), new Date())}</span>}
      </span>
      <span className="block truncate text-detail text-ink-muted">
        {result.kind === "message"
          ? result.message.snippet.map((part, index) =>
              part.is_match ? (
                <mark key={index} className="bg-transparent font-semibold text-ink">
                  {part.text}
                </mark>
              ) : (
                part.text
              ),
            )
          : note}
      </span>
    </span>
  );
}

function Hint({ keys, label }: { keys: string; label: string }) {
  return (
    <span className="flex items-center gap-2">
      <kbd className="rounded-small bg-selected px-2 py-1 font-sans font-medium">{keys}</kbd> {label}
    </span>
  );
}

function describeResult(result: SearchResult): { title: string; note?: string } {
  if (result.kind === "agent") return { title: result.agent.name, note: result.agent.role };
  return { title: result.thread.title, note: result.agent.name };
}

function buildResultPath(result: SearchResult): string {
  if (result.kind === "agent") return buildAgentPath(result.agent.id);
  if (result.kind === "conversation") return buildThreadPath(result.agent.id, result.thread.id);
  return buildMessagePath(result.agent.id, result.thread.id, result.message.position);
}
