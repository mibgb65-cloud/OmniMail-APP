import type { ComposeDraftState } from "../types/settings";

export function draftContentFingerprint(d: ComposeDraftState): string {
  return JSON.stringify([
    d.id,
    d.accountId,
    d.unlockIdentity,
    d.to,
    d.cc,
    d.bcc,
    d.subject,
    d.scheduledAtUnixMs,
    d.attachments.map((a) => [a.id, a.status, a.filePath]),
    d.body,
    d.bodyHtml,
    d.calendarInvite,
  ]);
}
