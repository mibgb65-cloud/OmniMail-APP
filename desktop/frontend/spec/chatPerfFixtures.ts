import type {
  ChatBubble,
  ChatConversationDetail,
  ChatConversationList,
} from "../src/types/chat";

export function makeChatBubble(
  id: string,
  sentAtUnixMs: number,
  extra?: Partial<ChatBubble>,
): ChatBubble {
  return {
    id,
    threadId: "t-1",
    topicKey: "topic-1",
    accountId: "acc-1",
    accountTag: "Work",
    folder: "inbox",
    direction: "in",
    senderName: "Alice",
    senderEmail: "alice@example.test",
    avatarText: "A",
    avatarTone: "blue",
    recipients: "me@example.test",
    subject: "Plan",
    normalizedTopic: "Plan",
    cleanParagraphs: [`Msg ${id}`],
    fullParagraphs: [`Msg ${id}`],
    timeText: "10:00",
    fullTimeText: "2026-12-03 10:00",
    sentAtUnixMs,
    attachments: [],
    ...extra,
  };
}

export function makeChatDetail(
  messages: ChatBubble[],
  extra?: Partial<ChatConversationDetail>,
): ChatConversationDetail {
  const last = messages[messages.length - 1];
  return {
    conversation: {
      peerKey: "peer-alice",
      kind: "direct",
      displayName: "Alice",
      primaryEmail: "alice@example.test",
      alternateEmails: [],
      avatarText: "A",
      avatarTone: "blue",
      participantCount: 2,
      accountIds: ["acc-1"],
      accountTags: ["Work"],
      latestMailId: last?.id ?? "",
      latestDirection: "in",
      latestSubject: "Plan",
      snippet: "hi",
      timeText: "10:00",
      lastMsgAtUnixMs: last?.sentAtUnixMs ?? 0,
      unreadCount: 0,
      totalCount: extra?.totalMessageCount ?? messages.length,
    },
    groups: [],
    participants: [],
    topics: [],
    messages,
    sharedAttachments: [],
    defaultAccountId: "acc-1",
    defaultReplyMailId: last?.id ?? "",
    hasMoreOlder: false,
    nextBeforeCursor: "",
    totalMessageCount: messages.length,
    ...extra,
  };
}

export function makeChatListPayload(): ChatConversationList {
  return {
    vipPins: [],
    items: [makeChatDetail([makeChatBubble("m4", 400)]).conversation],
    directCount: 1,
    groupCount: 0,
    automatedCount: 0,
    automatedUnread: 0,
  };
}
