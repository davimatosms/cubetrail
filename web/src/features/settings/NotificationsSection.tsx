import { useSettings, useUpdateSettings } from "../../api/settings";
import type { NotificationSettings } from "../../domain/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";

const OPTIONS: { name: keyof NotificationSettings; label: string }[] = [
  { name: "needs_approval", label: "When an agent is waiting for me" },
  { name: "failure", label: "When something goes wrong" },
  { name: "schedule_done", label: "When a scheduled task finishes" },
];

export function NotificationsSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;

  return (
    <CardSection title="Notifications" note="They only show the agent's name, never the conversation.">
      {OPTIONS.map(({ name, label }) => (
        <CardRow key={name} title={label}>
          <Switch label={label} isOn={settings.notifications[name]} disabled={update.isPending} onChange={(isOn) => update.mutate({ notifications: { ...settings.notifications, [name]: isOn } })} />
        </CardRow>
      ))}
      {update.error && (
        <div className="py-3">
          <ErrorNotice error={update.error} />
        </div>
      )}
    </CardSection>
  );
}
