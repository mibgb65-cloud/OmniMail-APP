import { formatLocalizedTime, getCurrentLanguage, t } from "../i18n";
import type { EmailAccount } from "../types/account";
import type { MailItem } from "../types/mail";
import type { ComposeDraftState } from "../types/settings";
import { parseRecipientToken } from "../utils/recipientList";
import { selectedThreadMessage } from "./mailReadingPolicy";
import {
  resolveReplyTargets,
  validateRecipientTokens,
} from "../utils/replyTarget";

export interface ComposePrefillInput {
  copyDraftMailId?: string;
  accountId?: string;
  to?: string[];
  cc?: string[];
  bcc?: string[];
  subject?: string;
  body?: string;
  calendarInvite?: ComposeDraftState["calendarInvite"];
}

export interface ReplyComposeOptions {
  body?: string;
  prefillTo?: string[];
}

export function buildBrowserNewDraft(
  accounts: EmailAccount[],
  defaultAccountId: string,
  input?: ComposePrefillInput,
): ComposeDraftState {
  const accId =
    accounts.find((a) => a.id === input?.accountId)?.id ??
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
  options?: ReplyComposeOptions,
  selfEmail = "",
): ComposeDraftState {
  const prefix = mode === "forward" ? "Fwd: " : "Re: ";
  const cleanSub = mail.subject.replace(/^(Re|Fwd):\s*/i, "");
  const bodyLines =
    selectedThreadMessage(mail)?.bodyParagraphs.join("\n") ?? mail.snippet;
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
  const explicitTo = validateRecipientTokens(options?.prefillTo).valid;
  const replyTo =
    explicitTo.length > 0 ? explicitTo : resolveReplyTargets(mail).recipients;
  const seen = new Set([selfEmail.trim().toLowerCase()]);
  const unique = (token: string) => {
    const email = parseRecipientToken(token).email.toLowerCase();
    if (!email || seen.has(email)) return false;
    seen.add(email);
    return true;
  };
  const to =
    mode === "reply-all"
      ? [...replyTo, ...validateRecipientTokens(mail.recipients).valid].filter(
          unique,
        )
      : replyTo;
  const cc =
    mode === "reply-all"
      ? validateRecipientTokens(mail.cc).valid.filter(unique)
      : [];
  return {
    id: `draft-${Date.now()}`,
    mode,
    minimized: false,
    accountId: mail.accountId,
    lockedAccount: lockOriginal,
    to: mode === "forward" ? [] : to,
    cc,
    bcc: [],
    showCcBcc: cc.length > 0,
    subject: `${prefix}${cleanSub}`,
    body: mode === "forward" ? quoted : (options?.body ?? ""),
    attachments: [],
    savedAt: formatLocalizedTime("刚刚", getCurrentLanguage()),
    replyToMailId: mail.id,
  };
}
