import { useSyncExternalStore } from "react";
import type { CalendarMode } from "./calendarEvents";

const listeners = new Set<() => void>();
let query = "";
let queryProfile = "";
let target:
  | {
      profile: string;
      date: Date;
      uid: string;
      accountId?: string;
      view?: CalendarMode;
      revision: number;
    }
  | undefined;
let revision = 0;
const selectedDayByProfile: Record<string, string> = {};

const subscribe = (fn: () => void) => {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
};

export function formatIsoLocalDate(date: Date): string {
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  return `${y}-${m}-${d}`;
}

export const useCalendarSearch = (profile: string) =>
  useSyncExternalStore(
    subscribe,
    () => (queryProfile === profile ? query : ""),
    () => "",
  );

export function setCalendarSearch(profile: string, value: string) {
  queryProfile = profile;
  query = value;
  listeners.forEach((fn) => fn());
}

export function focusCalendarEvent(
  profile: string,
  date: Date,
  uid: string,
  view?: CalendarMode,
  accountId?: string,
) {
  target = { profile, date, uid, view, accountId, revision: ++revision };
  selectedDayByProfile[profile] = formatIsoLocalDate(date);
  queryProfile = profile;
  query = "";
  listeners.forEach((fn) => fn());
}

export function setSelectedCalendarDate(profile: string, date: Date) {
  const iso = formatIsoLocalDate(date);
  if (selectedDayByProfile[profile] === iso) return;
  selectedDayByProfile[profile] = iso;
  listeners.forEach((fn) => fn());
}

export const useSelectedCalendarDate = (profile: string) =>
  useSyncExternalStore(
    subscribe,
    () => selectedDayByProfile[profile] ?? "",
    () => "",
  );

export const useCalendarTarget = (profile: string) =>
  useSyncExternalStore(
    subscribe,
    () => (target?.profile === profile ? target : undefined),
    () => undefined,
  );
