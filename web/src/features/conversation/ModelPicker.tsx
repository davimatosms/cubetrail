import { Check, ChevronDown, ChevronLeft, ChevronRight } from "lucide-react";
import { useRef, useState, type KeyboardEvent, type ReactNode } from "react";
import { useModelGroups } from "../../api/aiProviders";
import type { Agent } from "../../domain/agent";
import { labelModelInUse, type ModelChoice, type ModelOption } from "../../domain/models";
import { Menu } from "../../shared/ui/Menu";

const CLAUDE = "claude-code";
const AUTOMATIC: ModelChoice = { provider: "", model: "" };

interface ModelPickerProps {
  agent: Agent;
  /** O modelo que escreveu a última resposta. */
  lastModel?: string;
  onChoose: (choice: ModelChoice) => void;
}

/** Escolhe o modelo do agente sem sair da conversa. Só aparece com a conta do Claude conectada. */
export function ModelPicker({ agent, lastModel, onChoose }: ModelPickerProps) {
  const claude = useModelGroups().find(({ provider }) => provider === CLAUDE);
  if (!claude) return null;
  const label = labelModelInUse(agent, claude.models, lastModel);

  return (
    <Menu
      label={`Model: ${label}`}
      align="right"
      opensUp
      triggerClassName="flex h-9 max-w-44 items-center gap-1 rounded-full px-3 text-detail text-ink-muted max-sm:px-1.5 hover:text-ink aria-expanded:bg-control aria-expanded:text-ink"
      trigger={
        <>
          <span className="truncate">{label}</span>
          <ChevronDown size={14} aria-hidden="true" className="shrink-0" />
        </>
      }
    >
      <ModelList agent={agent} models={claude.models} onChoose={onChoose} />
    </Menu>
  );
}

function ModelList({ agent, models, onChoose }: { agent: Agent; models: ModelOption[]; onChoose: (choice: ModelChoice) => void }) {
  const [openFamily, setOpenFamily] = useState<string | null>(null);
  const familyRef = useRef<HTMLButtonElement | null>(null);
  const isCurrent = (choice: ModelChoice) => choice.provider === agent.provider && choice.model === agent.model;
  const select = (choice: ModelChoice) => {
    if (!isCurrent(choice)) onChoose(choice);
  };

  return (
    <>
      <Option isCurrent={isCurrent(AUTOMATIC)} onSelect={() => select(AUTOMATIC)} detail="Lighter model for simple questions">
        Automatic
      </Option>
      <p className="mt-1.5 border-t border-line px-3 pt-3 pb-1 text-label text-ink-muted">Claude</p>
      {models.map(({ name, versions }) => {
        const choice = { provider: CLAUDE, model: name };
        if (!versions) {
          return (
            <Option key={name} isCurrent={isCurrent(choice)} onSelect={() => select(choice)}>
              Chosen by your plan
            </Option>
          );
        }
        return (
          <Family
            key={name}
            family={name}
            versions={versions}
            isOpen={openFamily === name}
            isCurrent={(model) => isCurrent({ provider: CLAUDE, model })}
            onSelect={(model) => select({ provider: CLAUDE, model })}
            onOpen={(button) => {
              familyRef.current = button;
              setOpenFamily(name);
            }}
            onClose={() => {
              familyRef.current?.focus();
              setOpenFamily(null);
            }}
          />
        );
      })}
      <p className="mt-1.5 border-t border-line pt-2.5 pr-1 pb-1 pl-3 text-label text-ink-muted">Applies to this agent from the next message.</p>
    </>
  );
}

/** Fora do componente, para o React chamar só quando a lista aparece. */
function focusFirstVersion(list: HTMLElement | null) {
  list?.querySelector<HTMLElement>("[role=menuitem]:not([data-back])")?.focus();
}

interface FamilyProps {
  family: string;
  versions: ModelOption[];
  isOpen: boolean;
  onOpen: (button: HTMLButtonElement) => void;
  onClose: () => void;
  isCurrent: (model: string) => boolean;
  onSelect: (model: string) => void;
}

function Family({ family, versions, isOpen, onOpen, onClose, isCurrent, onSelect }: FamilyProps) {
  const [latest] = versions;
  const name = `${family[0]?.toUpperCase()}${family.slice(1)}`;
  const chosen = isCurrent(family) ? latest : versions.find((option) => isCurrent(option.name));

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key !== "ArrowLeft" && event.key !== "Escape") return;
    event.stopPropagation();
    onClose();
  }

  return (
    <>
      <button
        type="button"
        role="menuitem"
        tabIndex={-1}
        aria-haspopup="menu"
        aria-expanded={isOpen}
        aria-current={chosen ? true : undefined}
        onClick={(event) => {
          event.stopPropagation(); // Um clique que chega ao menu o fecha.
          onOpen(event.currentTarget);
        }}
        onKeyDown={(event) => event.key === "ArrowRight" && onOpen(event.currentTarget)}
        className={`flex w-full items-center gap-2 rounded-field px-3 py-2 text-left hover:bg-control focus-visible:bg-control focus-visible:outline-none ${isOpen ? "bg-control" : ""}`}
      >
        <span className="flex-1">{name}</span>
        {chosen && <Check size={16} aria-hidden="true" />}
        <span className="text-detail text-ink-muted">{(chosen ?? latest)?.label?.slice(name.length + 1)}</span>
        <ChevronRight size={14} aria-hidden="true" className="text-ink-muted" />
      </button>
      {isOpen && (
        <div
          role="menu"
          aria-label={`${name} versions`}
          ref={focusFirstVersion}
          onKeyDown={handleKeyDown}
          className="absolute right-full bottom-0 mr-2 w-58 rounded-card border border-line bg-card p-1.5 shadow-float max-sm:right-0 max-sm:mr-0 max-sm:min-h-full max-sm:w-full"
        >
          <button
            type="button"
            role="menuitem"
            data-back
            tabIndex={-1}
            aria-label="Back to models"
            onClick={(event) => {
              event.stopPropagation();
              onClose();
            }}
            className="flex w-full items-center gap-2 rounded-field px-3 py-2 text-left font-medium hover:bg-control focus-visible:bg-control focus-visible:outline-none sm:hidden"
          >
            <ChevronLeft size={14} aria-hidden="true" /> {name}
          </button>
          <Option isCurrent={isCurrent(family)} onSelect={() => onSelect(family)} detail={`${latest?.label} right now`}>
            Always the latest
          </Option>
          <div className="mx-1.5 my-1.5 border-t border-line" />
          {versions.map((option) => (
            <Option key={option.name} isCurrent={isCurrent(option.name)} onSelect={() => onSelect(option.name)}>
              {option.label}
            </Option>
          ))}
        </div>
      )}
    </>
  );
}

function Option({ isCurrent, onSelect, detail, children }: { isCurrent: boolean; onSelect: () => void; detail?: string; children: ReactNode }) {
  return (
    <button type="button" role="menuitem" tabIndex={-1} aria-current={isCurrent || undefined} onClick={onSelect} className="flex w-full items-center gap-2 rounded-field px-3 py-2 text-left hover:bg-control focus-visible:bg-control focus-visible:outline-none">
      <span className="flex-1">
        {children}
        {detail && <span className="block text-label text-ink-muted">{detail}</span>}
      </span>
      {isCurrent && <Check size={16} aria-hidden="true" />}
    </button>
  );
}
