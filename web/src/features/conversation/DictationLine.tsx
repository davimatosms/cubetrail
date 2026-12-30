import { Check, ChevronDown } from "lucide-react";
import { Menu, MenuItem } from "../../shared/ui/Menu";
import { DICTATION_LANGUAGES, type Dictation, type DictationLanguage, type DictationProblem } from "./useDictation";

const LANGUAGES = Object.keys(DICTATION_LANGUAGES) as DictationLanguage[];

interface DictationLineProps {
  dictation: Dictation;
  onStart: (language: DictationLanguage) => void;
}

/** O que o ditado está fazendo, ou por que não começou. */
export function DictationLine({ dictation, onStart }: DictationLineProps) {
  const { state, language, problem } = dictation;
  if (!dictation.isOn) return problem && <DictationProblemLine dictation={dictation} problem={problem} onStart={onStart} />;
  return (
    <div className="flex min-h-7 items-center gap-2 px-1 pb-2.5 text-detail">
      <span role="status">
        {{ starting: "Starting", preparing: "Downloading", listening: "Listening in", idle: "" }[state]}
        <span className="sr-only"> {DICTATION_LANGUAGES[language]}</span>
      </span>
      <Menu
        label={`Dictation language: ${DICTATION_LANGUAGES[language]}`}
        opensUp
        listClassName="w-56"
        triggerClassName="flex items-center gap-1 rounded-full bg-control px-2.5 py-1 hover:bg-selected"
        trigger={
          <>
            {DICTATION_LANGUAGES[language]} <ChevronDown size={14} aria-hidden="true" />
          </>
        }
      >
        {LANGUAGES.map((option) => (
          <MenuItem key={option} isCurrent={option === language} onSelect={() => option !== language && onStart(option)}>
            <span className="flex-1">
              {DICTATION_LANGUAGES[option]}
              {option === "pt-BR" && " (Brazil)"}
            </span>
            {option === language && <Check size={16} aria-hidden="true" />}
          </MenuItem>
        ))}
      </Menu>
      <span className="ml-auto text-ink-muted">Audio stays on this Mac</span>
    </div>
  );
}

function DictationProblemLine({ dictation, problem, onStart }: DictationLineProps & { problem: DictationProblem }) {
  const other: DictationLanguage = dictation.language === "en-US" ? "pt-BR" : "en-US";
  const [text, action, run] = {
    denied: ["CubeTrail can't use the microphone.", "Open System Settings", dictation.openSettings] as const,
    "no-microphone": ["No microphone found. Connect one and try again."] as const,
    unsupported: [`This Mac can't recognize ${DICTATION_LANGUAGES[dictation.language]} offline, so dictation stays off.`, `Use ${DICTATION_LANGUAGES[other]}`, () => onStart(other)] as const,
    failed: ["Dictation stopped. Try again."] as const,
  }[problem];
  return (
    <div className="flex min-h-7 items-center gap-2 px-1 pb-2.5 text-detail">
      <span className="size-2 shrink-0 rounded-full bg-attention" aria-hidden="true" />
      <span role="alert">{text}</span>
      {action && (
        <button type="button" onClick={run} className="ml-1 shrink-0 rounded-full border border-line px-3 py-1 hover:bg-control">
          {action}
        </button>
      )}
    </div>
  );
}
