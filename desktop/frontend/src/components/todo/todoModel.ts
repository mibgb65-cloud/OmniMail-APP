import { dayKey, eventAnchorDate, shiftDay } from "../calendar/calendarDates";
import {
  eventsOnDay,
  matchesCalendarSearch,
  seriesKey,
  type CalendarEvent,
} from "../calendar/calendarEvents";

export type TodoFilter = "all" | "open" | "done";
export type TodoEvent = CalendarEvent & { weekStarts?: number[] };

export function canComplete(event: CalendarEvent) {
  return event.method !== "CANCEL" && event.rsvp !== "declined";
}

export function hasEnded(event: CalendarEvent, now: Date) {
  return event.isAllDay
    ? dayKey(new Date(event.endAtMs - 1), true) < dayKey(now)
    : event.endAtMs <= now.getTime();
}

// 完成状态按邮箱和系列保存。同周选取首个仍可参加的场次，全部结束后定位最后一场。
function weeklyTasks(events: CalendarEvent[], now: Date) {
  const tasks: TodoEvent[] = [];
  const series = new Map<string, Map<number, CalendarEvent>>();
  for (const event of events) {
    if (!event.schedule?.frequency) {
      tasks.push(event);
      continue;
    }
    const key = seriesKey(event);
    const occurrences = series.get(key) ?? new Map<number, CalendarEvent>();
    occurrences.set(event.startAtMs, event);
    series.set(key, occurrences);
  }
  for (const occurrences of series.values()) {
    const sorted = [...occurrences.values()].sort(
      (a, b) => a.startAtMs - b.startAtMs,
    );
    const focus =
      sorted.find((event) => !hasEnded(event, now)) ??
      sorted[sorted.length - 1];
    tasks.push(
      sorted.length === 1
        ? focus
        : { ...focus, weekStarts: sorted.map((event) => event.startAtMs) },
    );
  }
  return tasks.sort((a, b) => a.startAtMs - b.startAtMs);
}

export function groupTasks(
  items: CalendarEvent[],
  start: Date,
  filter: TodoFilter,
  query: string,
  now = new Date(),
) {
  const key = query.trim().toLowerCase();
  const groups = new Map<string, TodoEvent[]>();
  const end = shiftDay(start, 7);
  const days = Array.from({ length: 7 }, (_, i) => shiftDay(start, i));
  const visible = items.filter((event) => {
    if (!canComplete(event) || (key && !matchesCalendarSearch(event, key)))
      return false;
    const anchor = eventAnchorDate(event);
    const day = anchor < start ? start : anchor;
    return day < end && eventsOnDay([event], day).length > 0;
  });
  const tasks = weeklyTasks(visible, now);
  let done = 0;
  for (const event of tasks) {
    const anchor = eventAnchorDate(event);
    const day = anchor < start ? start : anchor;
    if (event.completedAtMs) done++;
    if (
      filter !== "all" &&
      (filter === "done") !== Boolean(event.completedAtMs)
    )
      continue;
    const id = dayKey(day);
    const rows = groups.get(id) ?? [];
    rows.push(event);
    groups.set(id, rows);
  }
  return {
    done,
    total: tasks.length,
    groups: days.flatMap((day) => {
      const rows = groups.get(dayKey(day));
      return rows ? [{ day, rows }] : [];
    }),
  };
}
