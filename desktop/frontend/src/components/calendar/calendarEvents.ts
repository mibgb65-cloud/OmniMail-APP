import { listenCalendar, listCalendar } from "./calendarStore";
import { useEffect, useState } from "react";
import type { CalendarEvent } from "../../../bindings/omnimail/services/models";
import { isWailsDesktop } from "../../state/storageHelpers";
import { dayKey, shiftDay, weekStart } from "./calendarDates";

export { type CalendarEvent };
export type CalendarMode = "month" | "week" | "agenda";
export const seriesKey = (event: Pick<CalendarEvent, "accountId" | "uid">) =>
  JSON.stringify([event.accountId, event.uid]);
export function eventKey(
  event: Pick<CalendarEvent, "accountId" | "uid" | "schedule"> & {
    startAtMs?: number;
  },
) {
  return event.schedule?.frequency
    ? JSON.stringify([event.accountId, event.uid, event.startAtMs])
    : seriesKey(event);
}

// 目标同时带账户与 UID 时只匹配同一账户，避免相同 UID 跨账户误选。
export function resolveCalendarActive(
  matches: CalendarEvent[],
  selectedKey: string,
  target?: { uid: string; accountId?: string },
  dayMatches?: CalendarEvent[],
) {
  if (selectedKey) {
    const picked = matches.find((ev) => eventKey(ev) === selectedKey);
    if (picked) return picked;
  }
  if (target?.uid) {
    if (target.accountId) {
      const inDay = dayMatches?.find(
        (ev) => ev.accountId === target.accountId && ev.uid === target.uid,
      );
      return (
        inDay ??
        matches.find(
          (ev) => ev.accountId === target.accountId && ev.uid === target.uid,
        )
      );
    }
    return (
      dayMatches?.find((ev) => ev.uid === target.uid) ??
      matches.find((ev) => ev.uid === target.uid) ??
      matches[0]
    );
  }
  return matches[0];
}

export function pendingInvites(items: CalendarEvent[]) {
  const seen = new Set<string>();
  return items.filter((event) => {
    if (
      !event.messageId ||
      event.method !== "REQUEST" ||
      event.rsvp !== "pending"
    )
      return false;
    const key = seriesKey(event);
    if (seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}
export function matchesCalendarSearch(event: CalendarEvent, query: string) {
  return [
    event.title,
    event.meetingLink,
    event.location,
    event.description,
    event.organizerName,
    event.mailSubject,
    event.mailSnippet,
    ...(event.attendees ?? []).map((a) => [a.name, a.email].join(" ")),
  ].some((value) => value?.toLowerCase().includes(query));
}

export function eventSourceBucket(event: CalendarEvent): string {
  if (event.source === "ai_extracted") return "ai_extracted";
  if (event.source === "manual" || event.source === "agent") return "manual";
  return event.accountId;
}

export function calendarDays(at: Date, mode: CalendarMode) {
  const start =
    mode === "month"
      ? weekStart(new Date(at.getFullYear(), at.getMonth(), 1))
      : weekStart(at);
  return Array.from({ length: mode === "month" ? 42 : 7 }, (_, i) =>
    shiftDay(start, i),
  );
}

export function eventsOnDay(items: CalendarEvent[], day: Date) {
  const localStart = shiftDay(day, 0).getTime();
  const localEnd = shiftDay(day, 1).getTime();
  const utc = Date.parse(dayKey(day));
  return items.filter((item) =>
    item.isAllDay
      ? item.startAtMs < utc + 86400000 && item.endAtMs > utc
      : item.startAtMs < localEnd && item.endAtMs > localStart,
  );
}

export function eventStatus(event: CalendarEvent) {
  if (event.method === "CANCEL") return "cancelled";
  if (event.conflict) return "conflict";
  if (event.source === "ai_extracted" || event.source === "agent") return "ai";
  if (event.source === "manual") return "local";
  return event.rsvp || "accepted";
}

// 每组相互重叠的事件独立分列；不重叠的事件恢复整列宽度。
export function layoutDay(
  events: CalendarEvent[],
  minute: (at: number) => number,
) {
  const result: {
    event: CalendarEvent;
    start: number;
    end: number;
    column: number;
    columns: number;
  }[] = [];
  let columns: number[] = [];
  let groupStart = 0;
  let groupEnd = 0;
  const finish = () => {
    for (let i = groupStart; i < result.length; i++)
      result[i].columns = columns.length;
  };
  for (const event of events) {
    const start = minute(event.startAtMs);
    const end = Math.max(start + 1, minute(event.endAtMs));
    if (start >= groupEnd) {
      finish();
      columns = [];
      groupEnd = end;
      groupStart = result.length;
    } else groupEnd = Math.max(groupEnd, end);
    const free = columns.findIndex((until) => until <= start);
    const column = free < 0 ? columns.length : free;
    columns[column] = end;
    result.push({ event, start, end, column, columns: 1 });
  }
  finish();
  return result;
}

export function useCalendarEvents(
  profile: string,
  from: Date,
  to: Date,
  enabled = true,
) {
  const start = Math.min(from.getTime(), Date.parse(dayKey(from)));
  const end = Math.max(to.getTime(), Date.parse(dayKey(to)));
  const key = `${profile}/${start}/${end}`;
  const [state, setState] = useState<{
    key: string;
    items: CalendarEvent[];
    failed?: boolean;
  }>();
  useEffect(() => {
    if (!enabled || !profile) return;
    let generation = 0;
    const load = () => {
      const id = ++generation;
      void listCalendar(profile, start, end)
        .then((items) => {
          if (id === generation) setState({ key, items: items ?? [] });
        })
        .catch(() => {
          if (id === generation) setState({ key, items: [], failed: true });
        });
    };
    load();
    const off = listenCalendar(profile, load);
    return () => {
      generation++;
      off();
    };
  }, [key, start, end, profile, enabled]);
  return {
    items: state?.key === key ? state.items : [],
    loading: enabled && isWailsDesktop() && state?.key !== key,
    failed: state?.key === key && Boolean(state.failed),
  };
}
