import { useSyncExternalStore } from "react";

const listeners = new Set<() => void>();
let query = "";
let queryProfile = "";
let target:
  { profile: string; date: Date; uid: string; revision: number } | undefined;
let revision = 0;
const subscribe = (fn: () => void) => {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
};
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
export function focusCalendarEvent(profile: string, date: Date, uid: string) {
  target = { profile, date, uid, revision: ++revision };
  queryProfile = profile;
  query = "";
  listeners.forEach((fn) => fn());
}
export const useCalendarTarget = (profile: string) =>
  useSyncExternalStore(
    subscribe,
    () => (target?.profile === profile ? target : undefined),
    () => undefined,
  );
