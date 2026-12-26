export const timeFormatter = new Intl.DateTimeFormat("en-US", { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
const dateFormatter = new Intl.DateTimeFormat("en-US", { day: "2-digit", month: "2-digit" });
const weekdayFormatter = new Intl.DateTimeFormat("en-US", { weekday: "long" });
const longDateFormatter = new Intl.DateTimeFormat("en-US", { day: "numeric", month: "long" });

/** Hoje mostra a hora, ontem mostra "Yesterday", e antes disso mostra a data. */
export function formatActivityTime(date: Date, now: Date): string {
  if (isSameDay(date, now)) return timeFormatter.format(date);
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  return isSameDay(date, yesterday) ? "Yesterday" : dateFormatter.format(date);
}

/** Separador de dia na conversa: "Today, 14:28". */
export function formatDay(date: Date, now: Date): string {
  const day = isSameDay(date, now) ? "Today" : formatActivityTime(date, now);
  return `${day}, ${timeFormatter.format(date)}`;
}

/** Data próxima em palavras: "Tomorrow, 09:00", "Monday, 08:00" ou "December 13, 20:00". */
export function formatMoment(date: Date, now: Date): string {
  return `${describeDay(date, now)}, ${timeFormatter.format(date)}`;
}

export function describeDay(date: Date, now: Date): string {
  const startOf = (day: Date) => Date.UTC(day.getFullYear(), day.getMonth(), day.getDate());
  const daysAhead = (startOf(date) - startOf(now)) / 86_400_000;
  const nearby = { "-1": "Yesterday", "0": "Today", "1": "Tomorrow" }[String(daysAhead)];
  if (nearby) return nearby;
  if (daysAhead > 1 && daysAhead < 7) {
    return weekdayFormatter.format(date);
  }
  return longDateFormatter.format(date);
}

function isSameDay(first: Date, second: Date): boolean {
  return first.toDateString() === second.toDateString();
}

/** Quanto falta: "3 h 12 min", "12 min" ou "less than a minute". */
export function formatTimeLeft(date: Date, now: Date): string {
  const minutes = Math.floor((date.getTime() - now.getTime()) / 60_000);
  if (minutes < 1) return "less than a minute";
  return minutes < 60 ? `${minutes} min` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}
