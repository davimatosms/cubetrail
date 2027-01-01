import { AGENT_ACCESSORIES, AGENT_COLORS, type AgentAccessory, type AgentColor } from "../../domain/agent";
import { AgentAvatar } from "../../shared/penguin3d/AgentAvatar";
import { MASCOT_COLORS } from "../../shared/mascot/mascotArtwork";
import { Penguin3D } from "../../shared/penguin3d/Penguin3D";
import type { AgentDraft } from "./agentDraft";

const COLOR_NAMES: Record<AgentColor, string> = { lime: "Lime", violet: "Violet", blue: "Blue", teal: "Teal", pink: "Pink", red: "Red", ice: "Ice" };
const ACCESSORY_NAMES: Record<AgentAccessory, string> = { gradcap: "Graduation cap", beret: "Beret", headphones: "Headphones", glasses: "Glasses", hardhat: "Hard hat", megaphone: "Megaphone", visor: "Visor", bowtie: "Bow tie", none: "None" };

interface AppearancePanelProps {
  draft: AgentDraft;
  onChange: (changes: Partial<AgentDraft>) => void;
}

export function AppearancePanel({ draft, onChange }: AppearancePanelProps) {
  return (
    <aside aria-label="Appearance" className="w-100 shrink-0 overflow-y-auto rounded-panel bg-panel p-8 max-xl:w-full max-xl:overflow-visible">
      <div className="flex flex-col items-center text-center">
        <Penguin3D agent={draft} state="idle" height={300} isPlayful />
        <p className="mt-3 max-w-full text-section font-semibold wrap-anywhere">{draft.name || "No name"}</p>
        <p className="mt-1 max-w-full wrap-anywhere text-ink-muted">{draft.role || "No role"}</p>
      </div>
      <fieldset className="mt-10">
        <legend className="font-medium">Color</legend>
        <div className="mt-4 flex flex-wrap gap-4">
          <ColorOptions color={draft.color} onChange={(color) => onChange({ color })} />
        </div>
      </fieldset>
      <fieldset className="mt-8">
        <legend className="font-medium">Accessory</legend>
        <div className="mt-4 flex flex-wrap gap-3">
          {AGENT_ACCESSORIES.map((accessory) => (
            <label key={accessory} title={ACCESSORY_NAMES[accessory]} className="cursor-pointer rounded-full p-1 has-checked:ring-2 has-checked:ring-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-4 has-focus-visible:outline-focus">
              <input type="radio" name="accessory" aria-label={ACCESSORY_NAMES[accessory]} checked={draft.accessory === accessory} onChange={() => onChange({ accessory })} className="sr-only" />
              <AgentAvatar agent={{ color: draft.color, accessory }} size={52} />
            </label>
          ))}
        </div>
      </fieldset>
    </aside>
  );
}

export function ColorOptions({ color: selected, onChange }: { color: AgentColor; onChange: (color: AgentColor) => void }) {
  return (
    <>
      {AGENT_COLORS.map((color) => (
        <label key={color} title={COLOR_NAMES[color]} className="cursor-pointer rounded-full p-1 has-checked:ring-2 has-checked:ring-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-4 has-focus-visible:outline-focus">
          <input type="radio" name="color" aria-label={COLOR_NAMES[color]} checked={selected === color} onChange={() => onChange(color)} className="sr-only" />
          <span className="block size-8 rounded-full border-[6px]" style={{ background: MASCOT_COLORS[color].light, borderColor: MASCOT_COLORS[color].dark }} />
        </label>
      ))}
    </>
  );
}
