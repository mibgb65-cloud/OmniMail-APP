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
    endAtMs: end,
    timezone: browserZone(),
  };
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
  return `${formatter.format(start)} – ${formatter.format(end)}`;
}
