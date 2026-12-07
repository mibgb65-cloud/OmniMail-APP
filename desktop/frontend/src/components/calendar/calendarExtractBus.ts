import { useSyncExternalStore } from "react";
import type { MailItem } from "../../types/mail";

type ExtractEntry = {
  consentOpen: boolean;
  active: boolean;
  busy: boolean;
};

const entries = new Map<string, ExtractEntry>();
const listeners = new Set<() => void>();
const IDLE_ENTRY: ExtractEntry = {
  consentOpen: false,
  active: false,
  busy: false,
};

function emit() {
  listeners.forEach((fn) => fn());
}

function subscribe(fn: () => void) {
  listeners.add(fn);
  return () => {
    listeners.delete(fn);
  };
}

export function setMailScheduleConsent(mailId: string, consentOpen: boolean) {
  if (!mailId) return;
  const prev = entries.get(mailId) ?? IDLE_ENTRY;
  if (prev.consentOpen === consentOpen) return;
  entries.set(mailId, { ...prev, consentOpen });
  emit();
}

export function requestMailScheduleExtraction(mailId: string) {
  if (!mailId) return;
  const prev = entries.get(mailId) ?? IDLE_ENTRY;
  if (prev.busy) return;
  setMailScheduleConsent(mailId, true);
}

export function syncMailScheduleExtractState(
  mailId: string,
  active: boolean,
  busy: boolean,
) {
  if (!mailId) return;
  const prev = entries.get(mailId) ?? IDLE_ENTRY;
  if (prev.active === active && prev.busy === busy) return;
  entries.set(mailId, { ...prev, active, busy });
  emit();
}

export function useMailScheduleExtractEntry(mailId: string): ExtractEntry {
  return useSyncExternalStore(
    subscribe,
    () => entries.get(mailId) ?? IDLE_ENTRY,
    () => IDLE_ENTRY,
  );
}

export function canExtractMailSchedule(
  mail: Pick<MailItem, "folder" | "meetingInvite" | "attachments">,
  aiEnabled: boolean,
  desktop: boolean,
  sensitiveBlocked: boolean,
): boolean {
  if (!aiEnabled || !desktop || sensitiveBlocked || mail.meetingInvite) {
    return false;
  }
  if (["spam", "trash", "drafts"].includes(mail.folder)) return false;
  return !mail.attachments.some((a) => a.ext.toLowerCase() === "ics");
}
