import {
  useEffect,
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
} from "react";
import { formatLocalizedTime, getCurrentLanguage, t } from "../i18n";
import { composeApi } from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type { MailItem } from "../types/mail";
import type { ComposeDraftState } from "../types/settings";
import { splitRecipientTokens } from "../utils/recipientList";
import { draftContentFingerprint } from "./draftContentFingerprint";
import { isWailsDesktop } from "./storageHelpers";

export interface ComposePrefillInput {
  to?: string[];
  cc?: string[];
  bcc?: string[];
  subject?: string;
  body?: string;
  calendarInvite?: ComposeDraftState["calendarInvite"];
}

export type OpenPrefilledResult =
  | { status: "opened"; replacedExisting: boolean }
  | { status: "pin-locked" }
  | { status: "no-account" }
  | { status: "error"; message: string };

export function hasMeaningfulDraftContent(
  d: ComposeDraftState | null | undefined,
): boolean {
  if (!d) return false;
  if (
    d.to.length ||
    d.cc.length ||
    d.bcc.length ||
    d.subject.trim() ||
    d.attachments.length ||
    d.calendarInvite?.enabled
  ) {
    return true;
  }
  return (d.body.split(/(?:^|\n)--\s*\n/)[0] ?? "").trim().length > 0;
}

export async function flushDraftSnapshotBeforeReplace(
  prev: ComposeDraftState | null,
  lastSavedFp: string,
): Promise<boolean> {
  if (!prev) return false;
  const meaningful = hasMeaningfulDraftContent(prev);
  if (!isWailsDesktop()) return meaningful;
  if (meaningful) {
    if (draftContentFingerprint(prev) !== lastSavedFp) {
      await composeApi.saveDraft(prev).catch(() => undefined);
    }
    return true;
  }
  void composeApi.deleteDraft(prev.id).catch(() => undefined);
  return false;
}

export function appendAttachmentsToDraftRef(
  draftRef: MutableRefObject<ComposeDraftState | null>,
  setDraft: Dispatch<SetStateAction<ComposeDraftState | null>>,
  incoming: ComposeDraftState["attachments"],
  targetDraftId?: string,
): number {
  const base = draftRef.current;
  if (!incoming.length || !base || (targetDraftId && base.id !== targetDraftId))
    return 0;
  const optimistic = [...base.attachments, ...incoming];
  draftRef.current = { ...base, attachments: optimistic };
  setDraft((cur) => {
    if (!cur || (targetDraftId && cur.id !== targetDraftId)) return cur;
    const next = { ...cur, attachments: [...cur.attachments, ...incoming] };
    draftRef.current = next;
    return next;
  });
  return optimistic.reduce((sum, a) => sum + (a.sizeBytes ?? 0), 0);
}

export function useComposeAutoSave(
  draft: ComposeDraftState | null,
  lastSavedFpRef: MutableRefObject<string>,
  setDraft: Dispatch<SetStateAction<ComposeDraftState | null>>,
) {
  useEffect(() => {
    if (!draft || !isWailsDesktop()) return;
    const fp = draftContentFingerprint(draft);
    if (fp === lastSavedFpRef.current) return;
    const timer = window.setTimeout(() => {
      void composeApi
        .saveDraft(draft)
        .then((saved) => {
          lastSavedFpRef.current = draftContentFingerprint(saved);
          setDraft((prev) =>
            prev && prev.id === saved.id
              ? {
                  ...prev,
                  savedAt: saved.savedAt,
                  lockedAccount: saved.lockedAccount,
                }
              : prev,
          );
        })
        .catch(() => undefined);
    }, 2000);
    return () => window.clearTimeout(timer);
  }, [draft, lastSavedFpRef, setDraft]);
}

export function classifyCreateDraftFailure(
  parsed: { code: string; message: string },
  accountCount: number,
): OpenPrefilledResult {
  if (parsed.code === "ERR_PIN_REQUIRED") return { status: "pin-locked" };
  if (
    parsed.code === "ERR_INVALID_INPUT" &&
    (accountCount === 0 || /尚未添加任何邮箱|no.*account/i.test(parsed.message))
  ) {
    return { status: "no-account" };
  }
  return { status: "error", message: parsed.message };
}

export function buildBrowserNewDraft(
  accounts: EmailAccount[],
  defaultAccountId: string,
  input?: ComposePrefillInput,
): ComposeDraftState {
  const accId =
    accounts.find((a) => a.id === defaultAccountId)?.id ??
    accounts[0]?.id ??
    "acc-gmail";
  const cc = input?.cc ?? [];
  const bcc = input?.bcc ?? [];
  return {
    id: `draft-${Date.now()}`,
    mode: "new",
    minimized: false,
    accountId: accId,
    lockedAccount: false,
    to: input?.to ?? [],
    cc,
    bcc,
    showCcBcc: cc.length > 0 || bcc.length > 0,
    subject: input?.subject ?? "",
    calendarInvite: input?.calendarInvite,
    body: input?.body ?? "",
    attachments: [],
    savedAt: new Date().toTimeString().slice(0, 5),
  };
}

export function buildBrowserReplyDraft(
  mail: MailItem,
  mode: "reply" | "reply-all" | "forward",
  lockOriginal: boolean,
): ComposeDraftState {
  const prefix = mode === "forward" ? "Fwd: " : "Re: ";
  const cleanSub = mail.subject.replace(/^(Re|Fwd):\s*/i, "");
  const bodyLines =
    mail.messages[mail.messages.length - 1]?.bodyParagraphs.join("\n") ??
    mail.snippet;
  const quoted = [
    "",
    "",
    t("compose.quotedHeader"),
    t("compose.quotedFrom", { name: mail.senderName, email: mail.senderEmail }),
    t("compose.quotedDate", {
      time: formatLocalizedTime(mail.fullTimeText, getCurrentLanguage()),
    }),
    t("compose.quotedSubject", { subject: mail.subject }),
    "",
    bodyLines,
  ].join("\n");
  return {
    id: `draft-${Date.now()}`,
    mode,
    minimized: false,
    accountId: mail.accountId,
    lockedAccount: lockOriginal,
    to: mode === "forward" ? [] : [`${mail.senderName} <${mail.senderEmail}>`],
    cc: mode === "reply-all" && mail.cc ? splitRecipientTokens(mail.cc) : [],
    bcc: [],
    showCcBcc: mode === "reply-all",
    subject: `${prefix}${cleanSub}`,
    body: mode === "forward" ? quoted : "",
    attachments: [],
    savedAt: formatLocalizedTime("刚刚", getCurrentLanguage()),
    replyToMailId: mail.id,
  };
}
