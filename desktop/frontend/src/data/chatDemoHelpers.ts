import type {
  ChatAvatarTone,
  ChatBubble,
  ChatMemberBadge,
} from "../types/chat";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";

const TONES: ChatAvatarTone[] = [
  "blue",
  "indigo",
  "emerald",
  "amber",
  "slate",
  "rose",
];

export function normalizeSubjectTopic(subject: string): string {
  let out = subject.trim();
  const re = /^(?:\s*(?:re|fwd|fw|回复|转发|答复)\s*[:：]\s*)+/i;
  while (re.test(out)) out = out.replace(re, "").trim();
  return out || "（无主题）";
}

export function stripDemoQuotes(paragraphs: string[]): {
  clean: string[];
  trimmed: number;
  hasTrimmed: boolean;
} {
  const clean: string[] = [];
  let trimmed = 0;
  let hitBoundary = false;
  for (const p of paragraphs) {
    const line = p.trim();
    if (!line) continue;
    if (
      hitBoundary ||
      /^on\s+.+wrote\s*[:：]$/i.test(line) ||
      /^(?:在.+写道|---+\s*原始邮件)/i.test(line) ||
      line === "--"
    ) {
      hitBoundary = true;
      trimmed += 1;
      continue;
    }
    if (line.startsWith(">")) {
      trimmed += 1;
      continue;
    }
    clean.push(line);
  }
  if (clean.length === 0) {
    return { clean: paragraphs, trimmed: 0, hasTrimmed: false };
  }
  return { clean, trimmed, hasTrimmed: trimmed > 0 };
}

export function deriveDemoBadge(
  email: string,
  name: string,
  contacts: ContactItem[],
  selfEmails: Set<string>,
): ChatMemberBadge {
  const low = email.trim().toLowerCase();
  const matched = contacts.find(
    (c) =>
      c.email.toLowerCase() === low ||
      (c.alternateEmails ?? []).some((al) => al.toLowerCase() === low),
  );
  const display = matched?.name || name.trim() || low.split("@")[0] || "U";
  const avatarText = (display[0] ?? "U").toUpperCase();
  let hash = 0;
  for (let i = 0; i < low.length; i += 1) {
    hash = (hash * 31 + low.charCodeAt(i)) >>> 0;
  }
  return {
    name: display,
    email: low,
    avatarText: matched?.avatarText || avatarText,
    avatarTone: matched?.avatarTone ?? TONES[hash % TONES.length],
    isSelf: selfEmails.has(low),
  };
}

export function isAutomatedDemoSender(email: string): boolean {
  const local = email.trim().toLowerCase().split("@")[0] ?? "";
  return /^(noreply|no-reply|donotreply|notification|notifications|mailer-daemon|security|alerts)$/.test(
    local,
  );
}

export function extractDemoEmailList(
  raw?: string,
): Array<{ name: string; email: string }> {
  if (!raw?.trim()) return [];
  return raw
    .split(/[,;，]/)
    .map((part) => {
      const s = part.trim();
      const angle = s.match(/^(.*?)\s*<([^>]+)>$/);
      if (angle) {
        return { name: angle[1].trim(), email: angle[2].trim().toLowerCase() };
      }
      return s.includes("@")
        ? { name: "", email: s.toLowerCase() }
        : { name: s, email: "" };
    })
    .filter((x) => x.email.includes("@"));
}

export function makeDemoBubble(
  m: MailItem,
  tid: string,
  sLow: string,
  isOut: boolean,
  normTopic: string,
  ts: number,
  senderBadge: ChatMemberBadge,
  primaryContactEmail?: string,
): ChatBubble {
  const rawParas = m.messages[m.messages.length - 1]?.bodyParagraphs ?? [
    m.snippet,
  ];
  const stripped = stripDemoQuotes(rawParas);
  return {
    id: m.id,
    threadId: tid,
    topicKey: normTopic.toLowerCase(),
    accountId: m.accountId,
    accountTag: m.accountTag,
    folder: m.folder,
    direction: isOut ? "out" : "in",
    senderName: senderBadge.name,
    senderEmail: sLow,
    viaAliasEmail:
      !isOut &&
      primaryContactEmail &&
      sLow !== primaryContactEmail.toLowerCase()
        ? sLow
        : undefined,
    avatarText: senderBadge.avatarText,
    avatarTone: senderBadge.avatarTone,
    recipients: m.recipients,
    cc: m.cc,
    subject: m.subject,
    normalizedTopic: normTopic,
    cleanParagraphs: stripped.clean,
    fullParagraphs: rawParas,
    trimmedQuoteLines: stripped.trimmed,
    hasTrimmedQuote: stripped.hasTrimmed,
    bodyHtml: m.messages[m.messages.length - 1]?.bodyHtml,
    hasRemoteImages: m.hasRemoteImages,
    remoteImagesAllowed: m.remoteImagesAllowed,
    timeText: m.timeText,
    fullTimeText: m.fullTimeText,
    sentAtUnixMs: ts,
    unread: m.unread,
    starred: m.starred,
    outboxState:
      m.folder === "scheduled"
        ? "scheduled"
        : m.outboxError
          ? "failed"
          : m.statusBadge === "undo_pending"
            ? "undo_pending"
            : undefined,
    outboxNotBeforeMs: m.scheduledAt
      ? Date.parse(m.scheduledAt.replace(" ", "T")) || undefined
      : m.statusBadge === "undo_pending"
        ? ts + 8000
        : undefined,
    outboxError: m.outboxError,
    attachments: m.attachments,
    securityWarning: m.securityWarning,
  };
}
