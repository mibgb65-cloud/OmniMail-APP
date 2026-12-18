import { Events } from "@wailsio/runtime";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import type { CalendarEvent } from "../../../bindings/omnimail/services/models";
import { isWailsDesktop } from "../../state/storageHelpers";

// 浏览器演示使用当前页面内存，桌面端始终以空间数据库为准。
const preview = new Map<string, CalendarEvent[]>();
const changes = new EventTarget();

export function listenCalendar(profile: string, load: () => void) {
  if (isWailsDesktop())
    return Events.On("omnimail:calendar:changed", (event) => {
      if (event.data?.profileId === profile) load();
    });
  changes.addEventListener(profile, load);
  return () => changes.removeEventListener(profile, load);
}

export async function listCalendar(
  profile: string,
  start: number,
  end: number,
) {
  if (isWailsDesktop()) return MailService.ListCalendarEvents(start, end);
  return (preview.get(profile) ?? []).filter(
    (e) => e.startAtMs < end && e.endAtMs > start,
  );
}

export async function saveCalendarNote(
  profile: string,
  accountId: string,
  input: ComposeCalendarInput,
) {
  if (isWailsDesktop() || !profile)
    return MailService.SaveCalendarNote(accountId, "", input);
  const event: CalendarEvent = {
    uid: crypto.randomUUID(),
    accountId,
    title: input.title?.trim() ?? "",
    messageId: "",
    completedAtMs: 0,
    startAtMs: input.startAtMs,
    endAtMs: input.endAtMs,
    isAllDay: !!input.isAllDay,
    timezone: input.timezone ?? "",
    organizerName: "",
    organizerEmail: "",
    location: input.location ?? "",
    meetingLink: input.meetingLink ?? "",
    description: input.description ?? "",
    rsvp: "accepted",
    method: "PUBLISH",
    source: "manual",
    sequence: 0,
    prevStartAtMs: 0,
    prevEndAtMs: 0,
    attendees: [],
    mailSubject: "",
    mailSnippet: "",
    conflict: false,
  };
  const items = [...(preview.get(profile) ?? []), event];
  preview.set(
    profile,
    items.sort((a, b) => a.startAtMs - b.startAtMs),
  );
  changes.dispatchEvent(new Event(profile));
}

export async function setCalendarCompleted(
  profile: string,
  entry: CalendarEvent,
  done: boolean,
) {
  if (isWailsDesktop())
    return MailService.SetCalendarCompleted(
      profile,
      entry.accountId,
      entry.uid,
      done,
    );
  const items = preview.get(profile) ?? [];
  preview.set(
    profile,
    items.map((item) =>
      item.uid === entry.uid && item.accountId === entry.accountId
        ? { ...item, completedAtMs: done ? Date.now() : 0 }
        : item,
    ),
  );
  changes.dispatchEvent(new Event(profile));
}
