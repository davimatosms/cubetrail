import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { ModelSelect } from "../../shared/ui/ModelSelect";

export function DefaultModelsSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;

  return (
    <CardSection title="Default models" note="Used by agents that don't have their own model. Automatic uses Claude Code first, then ChatGPT, then local models. Simple questions get a lighter model of your plan, unless you choose one here.">
      <CardRow title="Simple tasks" description="Summaries and triage">
        <ModelSelect label="Model for simple tasks" emptyLabel="Automatic" value={settings.simple_model} onChange={(simple_model) => update.mutate({ simple_model })} className="w-52" />
      </CardRow>
      <CardRow title="Complex tasks" description="Architecture and final review">
        <ModelSelect label="Model for complex tasks" emptyLabel="Automatic" value={settings.complex_model} onChange={(complex_model) => update.mutate({ complex_model })} className="w-52" />
      </CardRow>
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}
