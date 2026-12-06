import type { AttachmentItem, FolderId, MailItem, MeetingInvite } from "./mail";

export type ChatViewMode = "list" | "chat";

export type ChatTabId = "all" | "people" | "direct" | "group" | "automated";

export type ChatConversationKind = "direct" | "group" | "automated";

export type ChatDirection = "in" | "out";

export type ChatAvatarTone = MailItem["avatarTone"];

export interface ChatConversationQueryInput {
  keyword?: string;
  accountIds?: string[];
  folder?: FolderId | "";
  labelIds?: string[];
  tab?: ChatTabId | "all";
  vipBoost?: boolean;
}

export interface ChatVipPin {
  peerKey: string;
  contactId?: string;
  displayName: string;
  primaryEmail: string;
  avatarText: string;
  avatarTone: ChatAvatarTone;
  unreadCount: number;
}

export interface ChatMemberBadge {
  name: string;
  email: string;
  avatarText: string;
  avatarTone: ChatAvatarTone;
  isSelf?: boolean;
}

export interface ChatConversationItem {
  peerKey: string;
  kind: ChatConversationKind;
  manualCategory?: "direct" | "automated";
  contactId?: string;
  threadId?: string;
  displayName: string;
  subtitle?: string;
  primaryEmail: string;
  alternateEmails: string[];
  avatarText: string;
  avatarTone: ChatAvatarTone;
  groupAvatars?: ChatMemberBadge[];
  participantCount: number;
  accountIds: string[];
  accountTags: string[];
  latestMailId: string;
  latestDirection: ChatDirection;
  latestSubject: string;
  snippet: string;
  timeText: string;
  lastMsgAtUnixMs: number;
  unreadCount: number;
  totalCount: number;
  vip?: boolean;
  starred?: boolean;
  hasAttachment?: boolean;
}

export interface ChatConversationList {
  vipPins: ChatVipPin[];
  items: ChatConversationItem[];
  directCount: number;
  groupCount: number;
  automatedCount: number;
  automatedUnread: number;
  automatedPreview?: string;
}

export interface ChatTopicSummary {
  topicKey: string;
  threadId: string;
  subject: string;
  messageCount: number;
  unreadCount: number;
  lastTimeText: string;
  lastMsgAtUnixMs: number;
}

export interface ChatPendingQuestion {
  id: string;
  text: string;
  sourceMailId: string;
}

export interface ChatPendingCard {
  mailId: string;
  deadlineText?: string;
  questions: ChatPendingQuestion[];
}

export interface ChatGroupSuggestion {
  title: string;
  subjectHint: string;
  reasonText: string;
  members: ChatMemberBadge[];
}

export interface ChatBubble {
  meetingInvite?: MeetingInvite;
  id: string;
  threadId: string;
  topicKey: string;
  accountId: string;
  accountTag: string;
  folder: string;
  direction: ChatDirection;
  senderName: string;
  senderEmail: string;
  viaAliasEmail?: string;
  avatarText: string;
  avatarTone: ChatAvatarTone;
  recipients: string;
  cc?: string;
  ccAddedNames?: string[];
  subject: string;
  normalizedTopic: string;
  cleanParagraphs: string[];
  fullParagraphs: string[];
  trimmedQuoteLines?: number;
  hasTrimmedQuote?: boolean;
  bodyHtml?: string;
  hasBodyHtml?: boolean;
  preferRichHtml?: boolean;
  hasRemoteImages?: boolean;
  remoteImagesAllowed?: boolean;
  timeText: string;
  fullTimeText: string;
  sentAtUnixMs: number;
  unread?: boolean;
  starred?: boolean;
  outboxJobId?: string;
  outboxState?: string;
  outboxNotBeforeMs?: number;
  outboxError?: string;
  attachments: AttachmentItem[];
  securityWarning?: MailItem["securityWarning"];
}

export interface ChatConversationDetail {
  conversation: ChatConversationItem;
  company?: string;
  title?: string;
  groups: string[];
  participants: ChatMemberBadge[];
  topics: ChatTopicSummary[];
  messages: ChatBubble[];
  sharedAttachments: AttachmentItem[];
  pendingReply?: ChatPendingCard;
  groupSuggestion?: ChatGroupSuggestion;
  defaultAccountId: string;
  defaultReplyMailId: string;
  historyIncomplete?: boolean;
  remoteRemaining?: number;
  historyAccountIds?: string[];
  hasMoreOlder?: boolean;
  nextBeforeCursor?: string;
  totalMessageCount?: number;
  allMessageIds?: string[];
}
