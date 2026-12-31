import { useRef, useState, type KeyboardEvent } from "react";
import { useSettings, useUpdateSettings } from "../../api/settings";
import { buildShortcut, describeShortcut } from "../../domain/shortcut";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { Button } from "../../shared/ui/Button";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";

const MODIFIER = /^(Control|Alt|Shift|Meta)/;

export function ShortcutSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  const [isRecording, setIsRecording] = useState(false);
  const [isRefused, setIsRefused] = useState(false);
  const buttonRef = useRef<HTMLButtonElement>(null);
  if (!settings) return null;

  function record(event: KeyboardEvent) {
    if (!isRecording || event.key === "Tab") return;
    event.preventDefault();
    event.stopPropagation();
    if (event.key === "Escape") return setIsRecording(false);
    if (MODIFIER.test(event.code)) return; // Ainda falta a última tecla.
    const shortcut = buildShortcut(event.nativeEvent);
    setIsRefused(!shortcut);
    if (!shortcut) return;
    setIsRecording(false);
    update.mutate({ shortcut });
  }

  const keys = describeShortcut(settings.shortcut);
  return (
    <CardSection title="Shortcut">
      <CardRow title="Ask from any app" description="In the Mac app, opens a field over what you are doing.">
        <Switch label="Ask from any app" isOn={settings.shortcut_on} disabled={update.isPending} onChange={(shortcut_on) => update.mutate({ shortcut_on })} />
      </CardRow>
      {settings.shortcut_on && (
        <CardRow title="Keys" description={<span role="status">{describeRecording(isRecording, isRefused)}</span>}>
          {!isRecording && (
            <span className="flex gap-1.5">
              <span className="sr-only">{keys.map(({ name }) => name).join(" ")}</span>
              {keys.map(({ symbol }) => (
                <kbd key={symbol} aria-hidden="true" className="rounded-small bg-control px-3 py-1.5 font-sans">
                  {symbol}
                </kbd>
              ))}
            </span>
          )}
          <Button
            ref={buttonRef}
            variant="secondary"
            onClick={() => {
              setIsRefused(false);
              setIsRecording(!isRecording);
              buttonRef.current?.focus(); // O WebKit não dá o foco a um botão clicado.
            }}
            onKeyDown={record}
            onKeyUp={(event) => isRecording && event.preventDefault()} // O espaço clicaria no botão.
            onBlur={() => setIsRecording(false)}
          >
            {isRecording ? "Cancel" : "Change"}
          </Button>
        </CardRow>
      )}
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}

function describeRecording(isRecording: boolean, isRefused: boolean): string {
  if (!isRecording) return "Click Change and press the new keys.";
  return isRefused ? "Use two of ⌃ ⌥ ⇧ ⌘ with a letter, a number or Space." : "Press the new keys now.";
}
