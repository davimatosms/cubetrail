import { useState } from "react";
import { useSettings, useUpdateSettings } from "../../api/settings";
import type { Settings } from "../../domain/settings";
import { CardRow, CardSection } from "../../shared/ui/Card";

type LimitName = "max_steps" | "turn_token_budget" | "tool_output_limit";

const LIMITS: { name: LimitName; title: string; description: string }[] = [
  { name: "max_steps", title: "Steps per turn", description: "For new agents. Each agent can have its own." },
  { name: "turn_token_budget", title: "Tokens per turn", description: "Shared by the agents in the same task. At the limit, they continue by themselves up to 10 times." },
  { name: "tool_output_limit", title: "Tool output", description: "In characters. Anything beyond this is cut." },
];

export function LimitsSection() {
  const { data: settings } = useSettings();
  if (!settings) return null;
  return (
    <CardSection title="Limits">
      {LIMITS.map((limit) => (
        // A key devolve o campo ao valor salvo quando ele muda.
        <LimitRow key={`${limit.name}-${settings[limit.name]}`} {...limit} settings={settings} />
      ))}
    </CardSection>
  );
}

function LimitRow({ name, title, description, settings }: { name: LimitName; title: string; description: string; settings: Settings }) {
  const [draft, setDraft] = useState(String(settings[name]));
  const update = useUpdateSettings();

  function save() {
    const value = Number(draft);
    if (value !== settings[name]) update.mutate({ [name]: value });
  }

  return (
    <CardRow title={title} description={update.error ? <span role="alert" className="inline-block text-danger first-letter:uppercase">{update.error.message}</span> : description}>
      <input
        type="number"
        inputMode="numeric"
        min={1}
        aria-label={title}
        aria-invalid={update.error ? true : undefined}
        value={draft}
        onChange={(event) => setDraft(event.target.value)}
        onBlur={save}
        onKeyDown={(event) => {
          if (event.key === "Enter") save();
        }}
        className="h-10 w-28 rounded-field border border-line bg-panel px-3 text-center"
      />
    </CardRow>
  );
}
