import type {
  ChatBubble,
  ChatConversationItem,
  ChatConversationKind,
  ChatMemberBadge,
} from "../types/chat";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import {
  cleanDemoLine,
  getDemoPeerCategoryOverride,
  shouldPreferDemoRichHtml,
  stripDemoQuotes,
} from "./chatDemoHelpers.ts";

export interface DemoBucket {
  item: ChatConversationItem;
  contact?: ContactItem;
  hasOutgoing: boolean;
  hasAutoSignal: boolean;
  members: ChatMemberBadge[];
  bubbles: ChatBubble[];
}

export function makeDemoBubble(
  m: MailItem,
  tid: string,
  sLow: string,
  isOut: boolean,
  normTopic: string,
  ts: number,
  senderBadge: ChatMemberBadge,
  convKind: ChatConversationKind,
  primaryContactEmail?: string,
): ChatBubble {
  const lastMsg = m.messages[m.messages.length - 1];
  const rawParas = lastMsg?.bodyParagraphs ?? [m.snippet];
  const stripped = stripDemoQuotes(rawParas);
  const fullClean = rawParas.map(cleanDemoLine).filter(Boolean);
  const bodyHtml = lastMsg?.bodyHtml;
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
    fullParagraphs: fullClean.length > 0 ? fullClean : stripped.clean,
    trimmedQuoteLines: stripped.trimmed,
    hasTrimmedQuote: stripped.hasTrimmed,
    bodyHtml,
    preferRichHtml: shouldPreferDemoRichHtml(
      isOut,
      convKind,
      bodyHtml,
      m.hasRemoteImages,
      rawParas,
    ),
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

export function mergeDemoBubbleIntoBucket(
  existing: DemoBucket,
  m: MailItem,
  bubble: ChatBubble,
  isOut: boolean,
  baseKind: ChatConversationKind,
  ts: number,
): void {
  existing.bubbles.push(bubble);
  if (isOut) existing.hasOutgoing = true;
  if (baseKind === "automated") existing.hasAutoSignal = true;
  existing.item.totalCount += 1;
  if (m.unread) existing.item.unreadCount += 1;
  if (m.starred) existing.item.starred = true;
  if (m.attachments.length > 0) existing.item.hasAttachment = true;
  if (ts >= existing.item.lastMsgAtUnixMs) {
    existing.item.lastMsgAtUnixMs = ts;
    existing.item.timeText = m.timeText;
    existing.item.latestMailId = m.id;
    existing.item.latestDirection = bubble.direction;
    existing.item.latestSubject = m.subject;
    existing.item.snippet =
      bubble.cleanParagraphs[0] || cleanDemoLine(m.snippet);
  }
}

export function finalizeDemoBuckets(buckets: Map<string, DemoBucket>): void {
  for (const [peerKey, b] of buckets.entries()) {
    if (b.item.kind === "group") continue;
    const manual = getDemoPeerCategoryOverride(peerKey);
    const finalKind: ChatConversationKind = manual
      ? manual
      : b.contact?.vip || b.hasOutgoing
        ? "direct"
        : b.hasAutoSignal
          ? "automated"
          : "direct";
    b.item.kind = finalKind;
    b.item.manualCategory = manual;
    for (const msg of b.bubbles) {
      msg.preferRichHtml = shouldPreferDemoRichHtml(
        msg.direction === "out",
        finalKind,
        msg.bodyHtml,
        msg.hasRemoteImages,
        msg.fullParagraphs,
      );
    }
  }
}
