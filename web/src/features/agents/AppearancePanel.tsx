import { AGENT_ACCESSORIES, AGENT_COLORS, type AgentAccessory, type AgentColor } from "../../domain/agent";
import { Mascot } from "../../shared/mascot/Mascot";
import { MASCOT_COLORS } from "../../shared/mascot/mascotArtwork";
import type { AgentDraft } from "./agentDraft";

const COLOR_NAMES: Record<AgentColor, string> = { lime: "Verde-limão", violet: "Violeta", blue: "Azul", teal: "Turquesa", pink: "Rosa", red: "Vermelho" };
const ACCESSORY_NAMES: Record<AgentAccessory, string> = { gradcap: "Capelo", beret: "Boina", headphones: "Fone", glasses: "Óculos", hardhat: "Capacete", none: "Nenhum" };

interface AppearancePanelProps {
  draft: AgentDraft;
  onChange: (changes: Partial<AgentDraft>) => void;
}

export function AppearancePanel({ draft, onChange }: AppearancePanelProps) {
  return (
    <aside aria-label="Aparência" className="w-100 shrink-0 overflow-y-auto rounded-2xl bg-panel p-8 max-xl:w-full max-xl:overflow-visible">
      <div className="flex flex-col items-center pt-8 text-center">
        <Mascot agent={draft} size={180} />
        <p className="mt-5 max-w-full text-xl font-semibold wrap-anywhere">{draft.name || "Sem nome"}</p>
        <p className="mt-1 max-w-full wrap-anywhere text-ink-muted">{draft.role || "Sem função"}</p>
      </div>
      <fieldset className="mt-10">
        <legend className="font-medium">Cor</legend>
        <div className="mt-4 flex flex-wrap gap-4">
          {AGENT_COLORS.map((color) => (
            <label key={color} title={COLOR_NAMES[color]} className="cursor-pointer rounded-full p-1 has-checked:ring-2 has-checked:ring-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-4 has-focus-visible:outline-ink">
              <input type="radio" name="color" aria-label={COLOR_NAMES[color]} checked={draft.color === color} onChange={() => onChange({ color })} className="sr-only" />
              <span className="block size-8 rounded-full border-[6px]" style={{ background: MASCOT_COLORS[color].light, borderColor: MASCOT_COLORS[color].dark }} />
            </label>
          ))}
        </div>
      </fieldset>
      <fieldset className="mt-8">
        <legend className="font-medium">Acessório</legend>
        <div className="mt-4 flex flex-wrap gap-3">
          {AGENT_ACCESSORIES.map((accessory) => (
            <label key={accessory} title={ACCESSORY_NAMES[accessory]} className="cursor-pointer rounded-[18px] p-1 has-checked:ring-2 has-checked:ring-ink has-focus-visible:outline-2 has-focus-visible:outline-offset-4 has-focus-visible:outline-ink">
              <input type="radio" name="accessory" aria-label={ACCESSORY_NAMES[accessory]} checked={draft.accessory === accessory} onChange={() => onChange({ accessory })} className="sr-only" />
              <Mascot agent={{ color: draft.color, accessory }} size={52} />
            </label>
          ))}
        </div>
      </fieldset>
    </aside>
  );
}
