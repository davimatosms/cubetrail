import { WEEKDAY_NAMES, type Frequency, type FrequencyKind } from "../../domain/schedule";
import { Select } from "../../shared/ui/Select";
import { TextField } from "../../shared/ui/TextField";

const KIND_LABELS: Record<Exclude<FrequencyKind, "custom">, string> = {
  daily: "Todo dia",
  weekdays: "Dias úteis",
  weekly: "Alguns dias da semana",
  hourly: "A cada hora",
};

export function FrequencyField({ value, onChange }: { value: Frequency; onChange: (frequency: Frequency) => void }) {
  const hasTime = value.kind === "daily" || value.kind === "weekdays" || value.kind === "weekly";

  function toggleDay(day: number) {
    onChange({ ...value, days: value.days.includes(day) ? value.days.filter((other) => other !== day) : [...value.days, day] });
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap gap-4">
        <label className="flex min-w-48 flex-1 flex-col gap-2 font-medium">
          Frequência
          <Select value={value.kind} onChange={(event) => onChange({ ...value, kind: event.target.value as FrequencyKind })} className="w-full font-normal">
            {value.cron && <option value="custom">Personalizada ({value.cron})</option>}
            {Object.entries(KIND_LABELS).map(([kind, label]) => (
              <option key={kind} value={kind}>
                {label}
              </option>
            ))}
          </Select>
        </label>
        {hasTime && <TextField label="Horário" type="time" required value={value.time} onChange={(event) => onChange({ ...value, time: event.target.value })} className="w-32 [color-scheme:dark]" />}
      </div>
      {value.kind === "weekly" && (
        <fieldset>
          <legend className="font-medium">Dias</legend>
          <div className="mt-2 flex flex-wrap gap-2">
            {WEEKDAY_NAMES.map((name, day) => (
              <label key={name} className="cursor-pointer rounded-full border border-line bg-card px-3.5 py-1.5 text-[13px] text-ink-muted has-checked:border-ink has-checked:text-ink has-focus-visible:outline-2 has-focus-visible:outline-ink">
                <input type="checkbox" aria-label={name} checked={value.days.includes(day)} onChange={() => toggleDay(day)} className="sr-only" />
                {name.slice(0, 3)}
              </label>
            ))}
          </div>
        </fieldset>
      )}
    </div>
  );
}
