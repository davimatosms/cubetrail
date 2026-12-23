import { useSettings, useUpdateSettings } from "../../api/settings";
import type { NotificationSettings } from "../../domain/settings";
import { ErrorNotice } from "../../shared/feedback/Notice";
import { CardRow, CardSection } from "../../shared/ui/Card";
import { Switch } from "../../shared/ui/Switch";

const OPTIONS: { name: keyof NotificationSettings; label: string }[] = [
  { name: "needs_approval", label: "Quando um agente esperar por mim" },
  { name: "failure", label: "Quando algo der errado" },
  { name: "schedule_done", label: "Quando uma tarefa agendada terminar" },
];

export function NotificationsSection() {
  const { data: settings } = useSettings();
  const update = useUpdateSettings();
  if (!settings) return null;

  return (
    <CardSection title="Notificações" note="Mostram só o nome do agente, nunca o conteúdo da conversa.">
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
