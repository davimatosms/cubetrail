import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { ModelSelect } from "../../shared/ui/ModelSelect";

/** Um segundo modelo confere comandos protegidos e mudanças em arquivos. O resto continua com a pessoa. */
export function ReviewerSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;
  return (
    <CardSection
      title="Automatic reviewer"
      note="A second model checks commands and file changes in the project. What looks safe runs without asking you. In doubt, you decide. Commands outside the protected area, apps, new sites and git push still ask you. Agents with full access skip this check."
    >
      <CardRow title="Reviewer" description="It can be wrong. Each check uses tokens.">
        <ModelSelect label="Model of the reviewer" emptyLabel="Off" value={settings.reviewer_model} onChange={(reviewer_model) => update.mutate({ reviewer_model })} className="w-52" />
      </CardRow>
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}
