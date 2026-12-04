import type {
  ChatBubbleDTO,
  ChatConversationDetailDTO,
  ChatConversationItemDTO,
  ChatMemberBadgeDTO,
} from "../../bindings/omnimail/internal/chatview/models";
import type {
  ChatAvatarTone,
  ChatBubble,
  ChatConversationDetail,
  ChatConversationItem,
  ChatConversationKind,
  ChatDirection,
  ChatMemberBadge,
} from "../types/chat";
import { mapAttachment } from "./mailMapper";

const VALID_TONES = new Set<ChatAvatarTone>([
  "blue",
  "indigo",
  "emerald",
  "amber",
  "slate",
  "rose",
]);

export function normalizeChatTone(raw?: string): ChatAvatarTone {
  return VALID_TONES.has(raw as ChatAvatarTone)
    ? (raw as ChatAvatarTone)
    : "blue";
}

export function mapChatBadge(b: ChatMemberBadgeDTO): ChatMemberBadge {
  return {
    name: b.name,
    email: b.email,
    avatarText: b.avatarText || "U",
    avatarTone: normalizeChatTone(b.avatarTone),
    isSelf: b.isSelf,
  };
}

export function mapChatConversationItem(
  it: ChatConversationItemDTO,
): ChatConversationItem {
  const kind: ChatConversationKind =
    it.kind === "group" || it.kind === "automated" ? it.kind : "direct";
  const dir: ChatDirection = it.latestDirection === "out" ? "out" : "in";
  return {
    peerKey: it.peerKey,
    kind,
    manualCategory:
      it.manualCategory === "direct" || it.manualCategory === "automated"
        ? it.manualCategory
        : undefined,
    contactId: it.contactId,
    threadId: it.threadId,
    displayName: it.displayName,
    subtitle: it.subtitle,
    primaryEmail: it.primaryEmail,
    alternateEmails: it.alternateEmails ?? [],
    avatarText: it.avatarText || "U",
    avatarTone: normalizeChatTone(it.avatarTone),
    groupAvatars: it.groupAvatars?.map(mapChatBadge),
    participantCount: it.participantCount || 2,
    accountIds: it.accountIds ?? [],
    accountTags: it.accountTags ?? [],
    latestMailId: it.latestMailId,
    latestDirection: dir,
    latestSubject: it.latestSubject,
    snippet: it.snippet,
    timeText: it.timeText,
    lastMsgAtUnixMs: it.lastMsgAtUnixMs,
    unreadCount: it.unreadCount ?? 0,
    totalCount: it.totalCount ?? 0,
    vip: it.vip,
    starred: it.starred,
    hasAttachment: it.hasAttachment,
  };
}

export function mapChatBubble(b: ChatBubbleDTO): ChatBubble {
  const cleanParagraphs = b.cleanParagraphs ?? [];
  // 后端在无引用剥离时会省略 fullParagraphs 以减半 JSON 体积，前端必须回退到 cleanParagraphs
  const fullParagraphs = b.fullParagraphs?.length
    ? b.fullParagraphs
    : cleanParagraphs;
  const hasBodyHtml = Boolean(
    (b as { hasBodyHtml?: boolean }).hasBodyHtml || b.bodyHtml,
  );
  return {
    id: b.id,
    meetingInvite: (b.meetingInvite ??
      undefined) as ChatBubble["meetingInvite"],
    threadId: b.threadId,
    topicKey: b.topicKey,
    accountId: b.accountId,
    accountTag: b.accountTag,
    folder: b.folder,
    direction: b.direction === "out" ? "out" : "in",
    senderName: b.senderName,
    senderEmail: b.senderEmail,
    viaAliasEmail: b.viaAliasEmail,
    avatarText: b.avatarText || "U",
    avatarTone: normalizeChatTone(b.avatarTone),
    recipients: b.recipients,
    cc: b.cc,
    ccAddedNames: b.ccAddedNames ?? undefined,
    subject: b.subject,
    normalizedTopic: b.normalizedTopic,
    cleanParagraphs,
    fullParagraphs,
    trimmedQuoteLines: b.trimmedQuoteLines,
    hasTrimmedQuote: b.hasTrimmedQuote,
    bodyHtml: b.bodyHtml,
    hasBodyHtml,
    preferRichHtml: Boolean(b.preferRichHtml),
    hasRemoteImages: b.hasRemoteImages,
    remoteImagesAllowed: b.remoteImagesAllowed,
    timeText: b.timeText,
    fullTimeText: b.fullTimeText,
    sentAtUnixMs: b.sentAtUnixMs,
    unread: b.unread,
    starred: b.starred,
    outboxJobId: b.outboxJobId,
    outboxState: b.outboxState,
    outboxNotBeforeMs: b.outboxNotBeforeMs,
    outboxError: b.outboxError,
    attachments: (b.attachments ?? []).map(mapAttachment),
    securityWarning: b.securityWarning
      ? {
          level: b.securityWarning.level === "danger" ? "danger" : "warning",
          title: b.securityWarning.title,
          detail: b.securityWarning.detail,
          spf: b.securityWarning.spf,
          dkim: b.securityWarning.dkim,
          dmarc: b.securityWarning.dmarc,
        }
      : undefined,
  };
}

export function mapChatDetail(
  d: ChatConversationDetailDTO,
): ChatConversationDetail {
  const ext = d as ChatConversationDetailDTO & {
    hasMoreOlder?: boolean;
    nextBeforeCursor?: string;
    totalMessageCount?: number;
    allMessageIds?: string[] | null;
  };
  const messages = (d.messages ?? []).map(mapChatBubble);
  return {
    conversation: mapChatConversationItem(d.conversation),
    company: d.company,
    title: d.title,
    groups: d.groups ?? [],
    participants: (d.participants ?? []).map(mapChatBadge),
    topics: d.topics ?? [],
    messages,
    sharedAttachments: (d.sharedAttachments ?? []).map(mapAttachment),
    pendingReply: d.pendingReply
      ? {
          mailId: d.pendingReply.mailId,
          deadlineText: d.pendingReply.deadlineText,
          questions: d.pendingReply.questions ?? [],
        }
      : undefined,
    groupSuggestion: d.groupSuggestion
      ? {
          title: d.groupSuggestion.title,
          subjectHint: d.groupSuggestion.subjectHint,
          reasonText: d.groupSuggestion.reasonText,
          members: (d.groupSuggestion.members ?? []).map(mapChatBadge),
        }
      : undefined,
    defaultAccountId: d.defaultAccountId,
    defaultReplyMailId: d.defaultReplyMailId,
    historyIncomplete: Boolean(d.historyIncomplete),
    remoteRemaining: d.remoteRemaining ?? 0,
    historyAccountIds: d.historyAccountIds ?? undefined,
    hasMoreOlder: Boolean(ext.hasMoreOlder),
    nextBeforeCursor: ext.nextBeforeCursor ?? "",
    totalMessageCount: ext.totalMessageCount ?? messages.length,
    allMessageIds: ext.allMessageIds ?? undefined,
  };
}
