import type { EmailAccount } from "../types/account";
import type {
  ChatBubble,
  ChatGroupSuggestion,
  ChatPendingCard,
  ChatTopicSummary,
} from "../types/chat";
import type { AttachmentItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import { deriveDemoBadge } from "./chatDemoHelpers.ts";

const RE_FALSE_QUESTION =
  /\b(?:need\s+help|unsubscribe|privacy\s+policy|view\s+in\s+browser|forgot\s+password|trouble\s+viewing|contact\s+us)\b|→|->/i;

export function buildDemoTopicsAndExtras(
  bubbles: ChatBubble[],
  contacts: ContactItem[],
  accounts: EmailAccount[],
  primaryEmail: string,
): {
  topics: ChatTopicSummary[];
  sharedAttachments: AttachmentItem[];
  pendingReply?: ChatPendingCard;
  groupSuggestion?: ChatGroupSuggestion;
} {
  const topicMap = new Map<string, ChatTopicSummary>();
  const attMap = new Map<string, AttachmentItem>();
  for (const b of bubbles) {
    const prev = topicMap.get(b.topicKey);
    if (!prev) {
      topicMap.set(b.topicKey, {
        topicKey: b.topicKey,
        threadId: b.threadId,
        subject: b.normalizedTopic,
        messageCount: 1,
        unreadCount: b.unread ? 1 : 0,
        lastTimeText: b.timeText,
        lastMsgAtUnixMs: b.sentAtUnixMs,
      });
    } else {
      prev.messageCount += 1;
      if (b.unread) prev.unreadCount += 1;
      if (b.sentAtUnixMs >= prev.lastMsgAtUnixMs) {
        prev.lastMsgAtUnixMs = b.sentAtUnixMs;
        prev.lastTimeText = b.timeText;
      }
    }
    for (const a of b.attachments) {
      attMap.set(`${a.name.toLowerCase()}|${a.sizeBytes}`, a);
    }
  }

  const last = bubbles[bubbles.length - 1];
  let pendingReply: ChatPendingCard | undefined;
  if (last && last.direction === "in" && last.cleanParagraphs.length <= 16) {
    const questions = last.cleanParagraphs
      .map((p) =>
        p
          .replace(/<\s*https?:\/\/[^>\s]+\s*>/gi, "")
          .replace(/https?:\/\/\S+/gi, "")
          .trim(),
      )
      .filter(
        (p) =>
          p.length >= 4 &&
          p.length <= 110 &&
          !RE_FALSE_QUESTION.test(p) &&
          (p.includes("？") || p.includes("?")),
      )
      .slice(0, 4)
      .map((p, idx) => ({
        id: `${last.id}-q-${idx + 1}`,
        text: p.replace(/^(?:\d+[.、)）]\s*|[-*•]\s*)/, "").trim(),
        sourceMailId: last.id,
      }));
    const dlMatch = last.cleanParagraphs
      .join(" ")
      .match(/(?:周[一二三四五六日天]|明天|今日|今天|本周|\d{1,2}[:：]\d{2})/);
    if (questions.length > 0) {
      pendingReply = {
        mailId: last.id,
        deadlineText: dlMatch?.[0],
        questions,
      };
    }
  }

  const selfSet = new Set(accounts.map((a) => a.email.toLowerCase()));
  const others = contacts
    .filter(
      (c) =>
        !c.blocked &&
        c.email.toLowerCase() !== primaryEmail.toLowerCase() &&
        !selfSet.has(c.email.toLowerCase()),
    )
    .slice(0, 2);
  const groupSuggestion =
    others.length > 0
      ? {
          title: "发起项目多人讨论",
          subjectHint: last?.normalizedTopic ?? "",
          reasonText: `常与 ${others.map((o) => o.name).join("、")} 在同一项目的邮件中协作`,
          members: others.map((o) =>
            deriveDemoBadge(o.email, o.name, contacts, selfSet),
          ),
        }
      : undefined;

  return {
    topics: [...topicMap.values()].sort(
      (a, b) => b.lastMsgAtUnixMs - a.lastMsgAtUnixMs,
    ),
    sharedAttachments: [...attMap.values()],
    pendingReply,
    groupSuggestion,
  };
}
