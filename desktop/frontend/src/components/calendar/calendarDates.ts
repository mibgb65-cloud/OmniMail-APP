import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";

export function dayKey(date: Date, utc = false) {
  const year = utc ? date.getUTCFullYear() : date.getFullYear();
  const month = (utc ? date.getUTCMonth() : date.getMonth()) + 1;
  const day = utc ? date.getUTCDate() : date.getDate();
  return `${year}-${String(month).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
}

export function shiftDay(at: Date, by: number) {
  return new Date(at.getFullYear(), at.getMonth(), at.getDate() + by);
}

export function weekStart(at: Date) {
  return shiftDay(at, -((at.getDay() + 6) % 7));
}

export function browserZone() {
  return Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
}

export function newInvite(at?: Date): ComposeCalendarInput {
  const start = at ? new Date(at) : new Date();
  start.setHours(at ? 9 : start.getHours() + 1, 0, 0, 0);
  return {
    enabled: true,
    startAtMs: start.getTime(),
    endAtMs: start.getTime() + 3600000,
    timezone: browserZone(),
  };
}

export function newInviteAtHour(day: Date, hour: number): ComposeCalendarInput {
  const start = new Date(
    day.getFullYear(),
    day.getMonth(),
    day.getDate(),
    Math.min(23, Math.max(0, hour)),
    0,
    0,
    0,
  );
  return {
    enabled: true,
    startAtMs: start.getTime(),
    endAtMs: start.getTime() + 3600000,
    timezone: browserZone(),
  };
}

export function isoWeekNumber(at: Date): number {
  const utc = new Date(Date.UTC(at.getFullYear(), at.getMonth(), at.getDate()));
  const dayNum = utc.getUTCDay() || 7;
  utc.setUTCDate(utc.getUTCDate() + 4 - dayNum);
  const yearStart = new Date(Date.UTC(utc.getUTCFullYear(), 0, 1));
  return Math.ceil(((utc.getTime() - yearStart.getTime()) / 86400000 + 1) / 7);
}

export function utcOffsetLabels(at = new Date()): { utc: string; gmt: string } {
  const totalMin = -at.getTimezoneOffset();
  const sign = totalMin >= 0 ? "+" : "-";
  const abs = Math.abs(totalMin);
  const hh = Math.floor(abs / 60);
  const mm = abs % 60;
  const tail = mm ? `:${String(mm).padStart(2, "0")}` : "";
  return {
    utc: `UTC${sign}${String(hh).padStart(2, "0")}${tail}`,
    gmt: `GMT${sign}${hh}${tail}`,
  };
}

export function dateLeafParts(
  atMs: number,
  allDay: boolean,
  locale: string,
): { month: string; day: string } {
  const d = new Date(atMs);
  const dayNum = allDay ? d.getUTCDate() : d.getDate();
  const monthText = new Intl.DateTimeFormat(locale, {
    month: "short",
    timeZone: allDay ? "UTC" : undefined,
  }).format(d);
  return {
    month: locale.startsWith("en") ? monthText.toUpperCase() : monthText,
    day: String(dayNum).padStart(2, "0"),
  };
}

export function inputDate(at: number, allDay: boolean) {
  if (!at) return "";
  const d = new Date(at);
  if (allDay) return dayKey(d, true);
  return `${dayKey(d)}T${String(d.getHours()).padStart(2, "0")}:${String(d.getMinutes()).padStart(2, "0")}`;
}

export function switchAllDay(
  input: ComposeCalendarInput,
  isAllDay: boolean,
): ComposeCalendarInput {
  const fallback = newInvite();
  const a = new Date(input.startAtMs || fallback.startAtMs);
  const b = new Date(input.endAtMs || fallback.endAtMs);
  if (isAllDay) {
    const start = Date.parse(dayKey(a));
    const end = Date.parse(dayKey(b));
    return {
      ...input,
      isAllDay,
      startAtMs: start,
      endAtMs: Math.max(end, start + 86400000),
      timezone: "UTC",
    };
  }
  const start = Date.parse(`${dayKey(a, true)}T09:00`);
  const end = Date.parse(`${dayKey(b, true)}T09:00`);
  return {
    ...input,
    isAllDay,
    startAtMs: start,
    endAtMs: Math.max(end, start + 3600000),
    timezone: browserZone(),
  };
}

export function applyEventStartChange(
  event: ComposeCalendarInput,
  nextStartAtMs: number,
): ComposeCalendarInput {
  const minSpan = event.isAllDay ? 86400000 : 3600000;
  const prevSpan = (event.endAtMs || 0) - (event.startAtMs || 0);
  const preservedSpan = prevSpan > 0 ? prevSpan : minSpan;
  const nextEndAtMs =
    nextStartAtMs > 0 ? nextStartAtMs + preservedSpan : event.endAtMs;
  return {
    ...event,
    startAtMs: nextStartAtMs,
    endAtMs: nextEndAtMs,
  };
}

export function eventAnchorDate(
  event: Pick<ComposeCalendarInput, "startAtMs" | "isAllDay">,
): Date {
  const raw = new Date(event.startAtMs);
  return event.isAllDay ? new Date(`${dayKey(raw, true)}T12:00`) : raw;
}

export function eventTime(
  start: number,
  end: number,
  allDay: boolean,
  locale: string,
) {
  if (allDay) {
    const a = dayKey(new Date(start), true);
    const b = dayKey(new Date(end - 1), true);
    return a === b ? a : `${a} – ${b}`;
  }
  const formatter = new Intl.DateTimeFormat(locale, {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
  return `${formatter.format(start)}–${formatter.format(end)}`;
}
