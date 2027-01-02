import { X } from "lucide-react";
import { useState, type ReactNode } from "react";
import { AGENT_COLORS, type Agent, type Appearance } from "../../domain/agent";
import type { AgentState } from "../../domain/agentState";
import { buildAppearanceKey, findLook, findTint, LOOK_PARTS, PART_NAMES, pickOne, pickRandomLook, READY_LOOKS, TINTS, wearPiece, type LookPart } from "../../domain/look";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import type { PictureView } from "../../shared/penguin3d/avatar";
import { DressingRoomView } from "../../shared/penguin3d/DressingRoomView";
import { PenguinPicture } from "../../shared/penguin3d/PenguinPicture";
import { Button } from "../../shared/ui/Button";
import { DialogFrame } from "../../shared/ui/Dialog";
import { COLOR_NAMES } from "./colorNames";

type Tab = "looks" | "color" | LookPart;

const TABS: [Tab, string][] = [["looks", "Looks"], ["color", "Color"], ...PART_NAMES.map((part): [Tab, string] => [part, LOOK_PARTS[part].name])];
const STATES: [AgentState, string][] = [["idle", "Resting"], ["thinking", "Thinking"], ["working", "Working"], ["waiting", "Waiting"], ["done", "Done"]];

interface AppearanceEditorProps {
  agent: Appearance & Pick<Agent, "name" | "role">;
  onDone: (appearance: Appearance) => void;
  /** Fecha sem mudar nada. */
  onClose: () => void;
}

export function AppearanceEditor({ agent: { name, role, color, accessory, look }, onDone, onClose }: AppearanceEditorProps) {
  const [worn, setWorn] = useState<Appearance>({ color, accessory, look });
  const [past, setPast] = useState<Appearance[]>([]);
  const [tab, setTab] = useState<Tab>("looks");
  const [state, setState] = useState<AgentState>("idle");
  const [note, setNote] = useState("");

  const wear = (changes: Partial<Appearance>, message = "") => {
    setPast([...past, worn]);
    setWorn({ ...worn, ...changes });
    setNote(message);
  };

  return (
    <DialogFrame aria-label="Customize penguin" onClose={onClose} className="m-auto h-dvh w-[calc(100vw-2rem)] max-w-none overflow-hidden rounded-large p-0">
      <div className="flex h-full max-lg:flex-col">
        <section aria-label="Preview" className="relative min-h-0 min-w-0 flex-1 overflow-hidden">
          <DressingRoomView agent={worn} state={state}>
            <div className="pointer-events-none absolute top-7 left-8 max-w-1/2 text-ink-inverse">
              <p className="truncate text-page font-semibold">{name || "No name"}</p>
              <p className="truncate">{role || "No role"}</p>
            </div>
            <div className="absolute top-6 right-6 flex items-center gap-3 rounded-card bg-panel p-3 pr-4">
              <AgentAvatar agent={worn} size={44} state={state} />
              <AgentAvatar agent={worn} size={24} state={state} isCalm />
            </div>
            <div role="group" aria-label="See it in action" className="absolute bottom-6 left-1/2 flex -translate-x-1/2 gap-1 rounded-full bg-panel p-1">
              {STATES.map(([value, label]) => (
                <button key={value} type="button" aria-pressed={state === value} onClick={() => setState(value)} className={`h-9 rounded-full px-4 font-medium ${state === value ? "bg-control text-ink" : "text-ink-muted hover:text-ink"}`}>
                  {label}
                </button>
              ))}
            </div>
          </DressingRoomView>
        </section>

        <div className="flex min-h-0 w-120 shrink-0 flex-col p-7 pb-5 max-lg:h-1/2 max-lg:w-full">
          <div className="flex items-center justify-between">
            <h2 className="text-page font-semibold">Appearance</h2>
            <button type="button" aria-label="Close without changing" onClick={onClose} className="rounded-full p-2 text-ink-muted hover:bg-control hover:text-ink">
              <X size={18} aria-hidden="true" />
            </button>
          </div>
          <div role="group" aria-label="Parts" className="mt-4 flex gap-4 overflow-x-auto border-b border-line">
            {TABS.map(([value, label]) => (
              <button key={value} type="button" aria-pressed={tab === value} onClick={() => setTab(value)} className={`border-b-2 pb-2.5 font-medium ${tab === value ? "border-ink text-ink" : "border-transparent text-ink-muted hover:text-ink"}`}>
                {label}
              </button>
            ))}
          </div>
          {/* Outra chave, para cada aba começar do topo. */}
          <div key={tab} className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1 py-5">
            <Choices tab={tab} worn={worn} onWear={wear} />
          </div>
          <div className="flex gap-3 border-t border-line pt-4">
            <Button
              variant="secondary"
              disabled={past.length === 0}
              onClick={() => {
                setWorn(past.at(-1) ?? worn);
                setPast(past.slice(0, -1));
                setNote("");
              }}
            >
              Undo
            </Button>
            <Button variant="secondary" onClick={() => wear({ color: pickOne(AGENT_COLORS), look: pickRandomLook() }, "Not quite? Try again or undo.")}>
              Surprise me
            </Button>
            <Button className="ml-auto" onClick={() => onDone(worn)}>
              Done
            </Button>
          </div>
          <p role="status" className="mt-2 h-5 text-detail text-ink-muted">
            {note}
          </p>
        </div>
      </div>
    </DialogFrame>
  );
}

function Choices({ tab, worn, onWear }: { tab: Tab; worn: Appearance; onWear: (changes: Partial<Appearance>, message?: string) => void }) {
  if (tab === "looks") {
    return (
      <Grid label="Looks">
        {READY_LOOKS.map(({ name, color, look }) => {
          const ready = { ...worn, color, look };
          return <ChoiceCard key={name} name={name} agent={ready} view="whole" isChosen={buildAppearanceKey(ready) === buildAppearanceKey(worn)} onClick={() => onWear({ color, look }, `${name} applied. Change any part you like.`)} />;
        })}
      </Grid>
    );
  }
  if (tab === "color") {
    return (
      <Grid label="Color">
        {AGENT_COLORS.map((color) => (
          <ChoiceCard key={color} name={COLOR_NAMES[color]} agent={{ ...worn, color }} view="avatar" isChosen={worn.color === color} onClick={() => onWear({ color })} />
        ))}
      </Grid>
    );
  }

  const look = findLook(worn);
  const { name, pieces } = LOOK_PARTS[tab];
  const piece = pieces[look[tab]];
  const tint = findTint(worn, look, tab);
  return (
    <>
      {piece?.tint && (
        <fieldset className="mb-5">
          <legend className="font-medium">{piece.name} color</legend>
          <div className="mt-3 flex flex-wrap gap-2">
            {/* A cor de origem pode não estar na lista. */}
            {[...(tint && !TINTS[tint] ? [tint] : []), ...Object.keys(TINTS)].map((color) => (
              <button
                key={color}
                type="button"
                aria-label={TINTS[color] ?? "Original"}
                title={TINTS[color] ?? "Original"}
                aria-pressed={tint === color}
                onClick={() => onWear({ look: { ...look, tints: { ...look.tints, [tab]: color } } })}
                className={`size-6.5 rounded-full border border-white/20 ${tint === color ? "outline-2 outline-offset-3 outline-ink" : ""}`}
                style={{ background: color }}
              />
            ))}
          </div>
        </fieldset>
      )}
      <Grid label={name}>
        {Object.entries(pieces).map(([id, { name: label }]) => {
          const isChosen = look[tab] === id;
          // O que está na mão cobriria a roupa na foto.
          const shown = { ...(isChosen ? look : wearPiece(look, tab, id)), ...(tab === "hand" ? {} : { hand: "none" }) };
          return <ChoiceCard key={id} name={label} agent={{ ...worn, look: shown }} view={tab} isChosen={isChosen} onClick={() => !isChosen && onWear({ look: wearPiece(look, tab, id) })} />;
        })}
      </Grid>
    </>
  );
}

function Grid({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label} className="grid grid-cols-3 gap-3">
      {children}
    </div>
  );
}

function ChoiceCard({ name, agent, view, isChosen, onClick }: { name: string; agent: Appearance; view: PictureView; isChosen: boolean; onClick: () => void }) {
  return (
    <button type="button" aria-pressed={isChosen} onClick={onClick} className={`overflow-hidden rounded-card border-2 bg-card text-left hover:bg-selected ${isChosen ? "border-ink" : "border-transparent"}`}>
      <PenguinPicture agent={agent} view={view} />
      <span className="block truncate px-3 py-2.5 text-detail font-medium">{name}</span>
    </button>
  );
}
