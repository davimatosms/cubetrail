import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { ModelSelect } from "../../shared/ui/ModelSelect";

export function DefaultModelsSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;

  return (
    <CardSection title="Modelos padrão" note="Usados pelos agentes que não têm um modelo próprio.">
      <CardRow title="Tarefas simples" description="Resumos e triagem">
        <ModelSelect label="Modelo para tarefas simples" emptyLabel="Automático" value={settings.simple_model} onChange={(simple_model) => update.mutate({ simple_model })} className="w-52" />
      </CardRow>
      <CardRow title="Tarefas complexas" description="Arquitetura e revisão final">
        <ModelSelect label="Modelo para tarefas complexas" emptyLabel="Automático" value={settings.complex_model} onChange={(complex_model) => update.mutate({ complex_model })} className="w-52" />
      </CardRow>
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}
