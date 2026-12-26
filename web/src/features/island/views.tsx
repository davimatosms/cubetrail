import { Check } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { useAgentState } from "../../api/useAgentState";
import { useDecideApproval } from "../../api/useDecideApproval";
import type { Agent } from "../../domain/agent";
import { STATE_DESCRIPTIONS, type AgentState } from "../../domain/agentState";
import { describeApproval, type Approval } from "../../domain/approval";
import { describeFileChanges, revealHiddenCharacters } from "../../domain/fileChange";
import { canAnswerOnIsland, type IslandEntry } from "../../domain/island";
import { WORK_DESCRIPTIONS, type WorkKind } from "../../domain/toolActivity";
import { buildThreadPath } from "../../routes";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Mascot } from "../../shared/mascot/Mascot";
import { MASCOT_COLORS } from "../../shared/mascot/mascotArtwork";
import { WorkBadge } from "../../shared/mascot/WorkBadge";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";
import { Button } from "../../shared/ui/Button";
import { MIN_READING_MS } from "../approvals/useDecisionShortcuts";
import { tellMac } from "./useMac";

const openConversation = ({ thread }: IslandEntry) => tellMac({ open: buildThreadPath(thread.agent_id, thread.id) });

function useEntryState({ thread, approval, hasFinished }: IslandEntry): { state: AgentState; work?: WorkKind; text: string } {
  const { state, work } = useAgentState(thread, approval !== undefined);
  if (hasFinished) return { state: "done", text: "Done" };
  return { state, work, text: (work ? WORK_DESCRIPTIONS[work] : STATE_DESCRIPTIONS[state]).replace("…", "") };
}

function Sign({ state, work, size }: { state: AgentState; work?: WorkKind; size: number }) {
  if (work) return <WorkBadge kind={work} size={size} />;
  if (state === "done") return <Check size={16} strokeWidth={3} aria-hidden="true" className="shrink-0 text-success" />;
  if (state === "waiting") return <span aria-hidden="true" className="size-2 shrink-0 rounded-full bg-attention" />;
  return (
    <svg width="20" height="8" viewBox="0 0 20 8" aria-hidden="true" fill="currentColor" className="island-dots shrink-0">
      <circle cx="3" cy="4" r="2.5" />
      <circle cx="10" cy="4" r="2.5" />
      <circle cx="17" cy="4" r="2.5" />
    </svg>
  );
}

/** Fechada: os rostos à esquerda da câmera e o que acontece à direita. */
export function Strip({ entries, maxFaces, faceStep }: { entries: IslandEntry[]; maxFaces: number; faceStep: number }) {
  const [first] = entries;
  const working = entries.filter(({ hasFinished }) => !hasFinished).length;
  return (
    <>
      {entries.slice(0, maxFaces).map((entry, i) => (
        <StripFace key={entry.agent.id} entry={entry} left={10 + i * faceStep} order={maxFaces - i} />
      ))}
      <div role="status" className="absolute inset-y-0 right-3 flex items-center gap-[7px] text-xs font-semibold whitespace-nowrap">
        {first && (entries.length === 1 || first.approval || working === 0) ? (
          <StripSign entry={first} />
        ) : (
          <>
            <Sign state="thinking" size={20} /> {working} working
          </>
        )}
      </div>
    </>
  );
}

function StripFace({ entry, left, order }: { entry: IslandEntry; left: number; order: number }) {
  const { state } = useEntryState(entry);
  return (
    <span className="absolute inset-y-0 flex items-center" style={{ left, zIndex: order }}>
      <Mascot agent={entry.agent} size={24} state={state} isCalm />
    </span>
  );
}

function StripSign({ entry }: { entry: IslandEntry }) {
  const { state, work, text } = useEntryState(entry);
  // Ao lado da câmera cabe uma palavra. O resto ficaria atrás dela.
  const label = work ? text.split(" ")[0] : text;
  return (
    <>
      <Sign state={state} work={work} size={20} />
      <span className="sr-only">{entry.agent.name}: </span>
      <span className={state === "waiting" ? "text-attention" : ""}>{label}</span>
    </>
  );
}

/** Todos que estão trabalhando. */
export function ListView({ entries }: { entries: IslandEntry[] }) {
  return (
    <ul className="max-h-80 overflow-y-auto">
      {entries.map((entry) => (
        <li key={entry.agent.id}>
          <ListRow entry={entry} />
        </li>
      ))}
    </ul>
  );
}

function ListRow({ entry }: { entry: IslandEntry }) {
  const { state, work, text } = useEntryState(entry);
  return (
    <button type="button" onClick={() => openConversation(entry)} className="flex w-full items-center gap-3 rounded-xl py-[7px] text-left hover:brightness-125">
      <Mascot agent={entry.agent} size={34} state={state} isCalm />
      <span className="min-w-0 flex-1">
        <span className="block truncate text-sm leading-[18px] font-semibold">{entry.agent.name}</span>
        <span className={`block truncate text-[13px] leading-[17px] ${state === "waiting" ? "text-attention" : "text-ink-muted"}`}>{(entry.hasFinished && findAnswer(entry)) || text}</span>
      </span>
      <Sign state={state} work={work} size={26} />
    </button>
  );
}

function findAnswer({ thread }: IslandEntry): string | undefined {
  return thread.preview_role === "agent" ? thread.preview : undefined;
}

/** A primeira parte da resposta. */
export function AnswerView({ entry }: { entry: IslandEntry }) {
  return (
    <WithFace agent={entry.agent} state="done">
      <h1 className="flex gap-1 text-[13px] font-semibold text-success">
        <span className="truncate">{entry.agent.name}</span> finished
      </h1>
      <p className="mt-[3px] line-clamp-2 text-sm leading-5 wrap-anywhere">{findAnswer(entry)}</p>
      <button type="button" onClick={() => openConversation(entry)} className="mt-2 text-[13px] font-semibold text-news hover:underline">
        Open conversation
      </button>
    </WithFace>
  );
}

export function RequestView({ entry, approval }: { entry: IslandEntry; approval: Approval }) {
  const decide = useDecideApproval();
  const description = describeApproval(approval);
  const canAnswer = canAnswerOnIsland(description, approval.concern);
  // A ilha abre sozinha, talvez embaixo do mouse. Um clique que era de outro app não responde ao pedido.
  const [isReady, setIsReady] = useState(false);
  useEffect(() => {
    const timer = setTimeout(() => setIsReady(true), MIN_READING_MS);
    return () => clearTimeout(timer);
  }, []);
  const isLocked = !isReady || decide.isPending || decide.isSuccess;

  return (
    <>
      <WithFace agent={entry.agent} state="waiting">
        <h1 className="flex gap-1 text-[13px] font-semibold whitespace-nowrap text-attention">
          <span className="truncate">{entry.agent.name}</span> needs you
        </h1>
        <p className={`mt-[3px] text-base leading-[21px] font-semibold wrap-anywhere ${canAnswer ? "" : "line-clamp-2"}`}>{description.question}</p>
        {canAnswer ? (
          <>
            {description.files.length > 0 && <p className="mt-[3px] text-[13px] text-ink-muted">{describeFileChanges(description.files)}</p>}
            {description.facts.map(({ label, value, isCode }) => (
              <p key={label} className="mt-[3px] text-[13px] whitespace-pre-wrap text-ink-muted wrap-anywhere">
                {label}: <span className={isCode ? "font-mono text-xs text-ink" : "text-ink"}>{revealHiddenCharacters(value)}</span>
              </p>
            ))}
          </>
        ) : (
          <p className="mt-[3px] text-[13px] text-ink-muted">Open it to see everything before you answer.</p>
        )}
      </WithFace>
      <div className="mt-3.5 flex gap-2.5 *:flex-1">
        {canAnswer && (
          <>
            <Button disabled={isLocked} onClick={() => decide.mutate({ approvalId: approval.id, decision: "approved" })}>
              {approval.can_always_allow ? "Allow once" : "Approve"}
            </Button>
            <Button variant="secondary" disabled={isLocked} onClick={() => decide.mutate({ approvalId: approval.id, decision: "rejected" })}>
              Reject
            </Button>
          </>
        )}
        <Button variant={canAnswer ? "secondary" : "primary"} onClick={() => openConversation(entry)}>
          Open
        </Button>
      </div>
      {decide.error && (
        <div className="mt-3">
          <ErrorNotice error={decide.error} />
        </div>
      )}
    </>
  );
}

function WithFace({ agent, state, children }: { agent: Agent; state: AgentState; children: ReactNode }) {
  const { light, dark } = MASCOT_COLORS[agent.color];
  return (
    <div className="flex items-center gap-4">
      <div aria-hidden="true" className="relative size-19 shrink-0 overflow-hidden rounded-[20px]" style={{ background: `linear-gradient(160deg, ${light}, ${dark})` }}>
        <div className="absolute -top-7 left-1/2 -translate-x-1/2">
          <Penguin3D agent={agent} state={state} height={150} />
        </div>
      </div>
      <div className="min-w-0 flex-1">{children}</div>
    </div>
  );
}
