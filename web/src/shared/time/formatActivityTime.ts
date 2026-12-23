const timeFormatter = new Intl.DateTimeFormat("pt-BR", { hour: "2-digit", minute: "2-digit" });
const dateFormatter = new Intl.DateTimeFormat("pt-BR", { day: "2-digit", month: "2-digit" });
const weekdayFormatter = new Intl.DateTimeFormat("pt-BR", { weekday: "long" });
const longDateFormatter = new Intl.DateTimeFormat("pt-BR", { day: "numeric", month: "long" });

/** Hoje mostra a hora, ontem mostra "Ontem", e antes disso mostra a data. */
export function formatActivityTime(date: Date, now: Date): string {
  if (isSameDay(date, now)) return timeFormatter.format(date);
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  return isSameDay(date, yesterday) ? "Ontem" : dateFormatter.format(date);
}

/** Separador de dia na conversa: "Hoje, 14:28". */
export function formatDay(date: Date, now: Date): string {
  const day = isSameDay(date, now) ? "Hoje" : formatActivityTime(date, now);
  return `${day}, ${timeFormatter.format(date)}`;
}

/** Data próxima em palavras: "Amanhã, 09:00", "Segunda, 08:00" ou "13 de dezembro, 20:00". */
export function formatMoment(date: Date, now: Date): string {
  return `${describeDay(date, now)}, ${timeFormatter.format(date)}`;
}

export function describeDay(date: Date, now: Date): string {
  const startOf = (day: Date) => Date.UTC(day.getFullYear(), day.getMonth(), day.getDate());
  const daysAhead = (startOf(date) - startOf(now)) / 86_400_000;
  const nearby = { "-1": "Ontem", "0": "Hoje", "1": "Amanhã" }[String(daysAhead)];
  if (nearby) return nearby;
  if (daysAhead > 1 && daysAhead < 7) {
    const weekday = weekdayFormatter.format(date).replace("-feira", "");
    return weekday.charAt(0).toUpperCase() + weekday.slice(1);
  }
  return longDateFormatter.format(date);
}

function isSameDay(first: Date, second: Date): boolean {
  return first.toDateString() === second.toDateString();
}
