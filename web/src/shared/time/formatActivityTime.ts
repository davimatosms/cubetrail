const timeFormatter = new Intl.DateTimeFormat("pt-BR", { hour: "2-digit", minute: "2-digit" });
const dateFormatter = new Intl.DateTimeFormat("pt-BR", { day: "2-digit", month: "2-digit" });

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

function isSameDay(first: Date, second: Date): boolean {
  return first.toDateString() === second.toDateString();
}
