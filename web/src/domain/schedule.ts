export type RunStatus = "running" | "waiting_approval" | "done" | "failed" | "interrupted";

export interface ScheduledRun {
  id: string;
  scheduled_for: string;
  status: RunStatus;
  error?: string;
  started_at: string;
  finished_at: string | null;
}

/** Os campos que a pessoa define em uma tarefa agendada. */
export interface ScheduleFields {
  title: string;
  prompt: string;
  cron: string;
  timezone: string;
  enabled: boolean;
}

export interface Schedule extends ScheduleFields {
  id: string;
  thread_id: string;
  agent_id: string;
  next_run_at: string | null;
  last_run: ScheduledRun | null;
}

export function isRunning({ last_run }: Schedule): boolean {
  return last_run?.status === "running" || last_run?.status === "waiting_approval";
}

export type FrequencyKind = "daily" | "weekdays" | "weekly" | "hourly" | "custom";

/** Frequência em linguagem comum. O servidor guarda como cron. */
export interface Frequency {
  kind: FrequencyKind;
  /** HH:MM */
  time: string;
  /** Domingo é 0. Só vale em "weekly". */
  days: number[];
  /** Expressão que a tela não sabe descrever, mantida como está. */
  cron: string;
}

export const WEEKDAY_NAMES = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
export const DEFAULT_FREQUENCY: Frequency = { kind: "weekdays", time: "09:00", days: [1], cron: "" };

const FIXED_TIME_CRON = /^(\d{1,2}) (\d{1,2}) \* \* (\*|1-5|[0-6](?:,[0-6])*)$/;

export function parseFrequency(cron: string): Frequency {
  if (cron === "0 * * * *") return { ...DEFAULT_FREQUENCY, kind: "hourly" };
  const [, minute, hour, days] = FIXED_TIME_CRON.exec(cron) ?? [];
  if (minute === undefined || hour === undefined || days === undefined) return { ...DEFAULT_FREQUENCY, kind: "custom", cron };

  const time = `${hour.padStart(2, "0")}:${minute.padStart(2, "0")}`;
  if (days === "*") return { ...DEFAULT_FREQUENCY, kind: "daily", time };
  if (days === "1-5") return { ...DEFAULT_FREQUENCY, kind: "weekdays", time };
  return { ...DEFAULT_FREQUENCY, kind: "weekly", time, days: days.split(",").map(Number) };
}

export function toCron({ kind, time, days, cron }: Frequency): string {
  if (kind === "custom") return cron;
  if (kind === "hourly") return "0 * * * *";
  const [hour, minute] = time.split(":").map(Number);
  const weekdays = { daily: "*", weekdays: "1-5", weekly: days.toSorted((first, second) => first - second).join(",") }[kind];
  return `${minute} ${hour} * * ${weekdays}`;
}

/** Texto para o meio de uma frase: "weekdays at 9:00". */
export function describeFrequency(cron: string): string {
  const { kind, time, days } = parseFrequency(cron);
  if (kind === "custom") return `custom schedule (${cron})`;
  if (kind === "hourly") return "every hour";
  const at = `at ${time.replace(/^0/, "")}`;
  if (kind === "daily") return `every day ${at}`;
  if (kind === "weekdays") return `weekdays ${at}`;
  const names = days.map((day) => WEEKDAY_NAMES[day] ?? "");
  return days.length === 1 ? `every ${names[0]} ${at}` : `${new Intl.ListFormat("en-US").format(names)} ${at}`;
}
