import { formatLocalizedTime, getCurrentLanguage, t } from "../i18n";
import type { EmailAccount } from "../types/account";
import type { AttachmentItem, MailItem } from "../types/mail";
import type { ComposeDraftState } from "../types/settings";

export interface SendMailPayload {
  accountId: string;
  to: string[];
  cc?: string[];
  subject: string;
  body: string;
  scheduledAt?: string;
  attachments?: ComposeDraftState["attachments"];
}

function mapDraftAttToMailAtt(
  att: ComposeDraftState["attachments"][number],
): AttachmentItem {
  const ext = (att.name.split(".").pop() ?? "file").toLowerCase();
  const kind: AttachmentItem["kind"] =
    /^(png|jpg|jpeg|gif|webp|bmp|svg|avif)$/.test(ext)
      ? "image"
      : ext === "pdf"
        ? "pdf"
        : /^(zip|rar|7z|tar|gz)$/.test(ext)
          ? "zip"
          : ext === "ics"
            ? "ics"
            : "other";
  return {
    id: att.id,
    name: att.name,
    ext,
    sizeText: att.sizeText,
    sizeBytes: att.sizeBytes ?? 0,
    kind,
    status: "ready",
  };
}

export function createSentMailItem(
  account: EmailAccount | undefined,
  payload: SendMailPayload,
): MailItem {
  const now = Date.now();
  const mailId = `mail-sent-${now}`;
  const targetFolder = payload.scheduledAt ? "scheduled" : "sent";
  const lang = getCurrentLanguage();
  const justNow = formatLocalizedTime("刚刚", lang);
  const senderName = account?.senderName ?? "OmniMail";
  const senderEmail = account?.email ?? "xinghe@studio.example";

  return {
    id: mailId,
    accountId: account?.id ?? "acc-gmail",
    accountTag: account?.shortTag ?? "Gmail",
    provider: account?.provider ?? "gmail",
    folder: targetFolder,
    senderName,
    senderEmail,
    avatarText: senderName.slice(0, 1).toUpperCase(),
    avatarTone: "slate",
    recipients: payload.to.join(", "),
    cc: payload.cc?.join(", "),
    subject: payload.subject || t("common.noSubject"),
    snippet: payload.body.slice(0, 72) || "—",
    timeText: payload.scheduledAt ? payload.scheduledAt.slice(5) : justNow,
    fullTimeText: payload.scheduledAt ?? justNow,
    receivedAtUnixMs: now,
    unread: false,
    starred: false,
    labels: [],
    scheduledAt: payload.scheduledAt,
    statusBadge: payload.scheduledAt
      ? t("compose.scheduledBadge", { time: payload.scheduledAt })
      : "undo_pending",
    attachments: (payload.attachments ?? []).map(mapDraftAttToMailAtt),
    messages: [
      {
        id: `msg-${now}`,
        senderName,
        senderEmail,
        recipients: payload.to.join(", "),
        timeText: payload.scheduledAt ?? justNow,
        bodyParagraphs: payload.body.split("\n").filter(Boolean),
      },
    ],
  };
}
