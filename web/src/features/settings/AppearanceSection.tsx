import { useSettings, useUpdateSettings } from "../../api/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";

export function AppearanceSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;

  return (
    <CardSection title="Appearance">
      <CardRow title="Animations" description="Penguins move and screens change smoothly. Reduce Motion on your Mac always turns this off.">
        <Switch label="Animations" isOn={settings.animations} disabled={update.isPending} onChange={(animations) => update.mutate({ animations })} />
      </CardRow>
      <CardRow title="Around the camera" description="In the Mac app, agents at work show up next to the camera, over any app.">
        <Switch label="Around the camera" isOn={settings.island} disabled={update.isPending} onChange={(island) => update.mutate({ island })} />
      </CardRow>
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}
