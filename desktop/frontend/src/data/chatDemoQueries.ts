import type { EmailAccount } from "../types/account";
import type {
  ChatConversationDetail,
  ChatConversationList,
  ChatConversationQueryInput,
} from "../types/chat";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import { buildDemoBuckets } from "./chatDemo.ts";
import { buildDemoTopicsAndExtras } from "./chatDemoExtras.ts";

export function buildDemoChatList(
  mails: MailItem[],
  contacts: ContactItem[],
  accounts: EmailAccount[],
  query: ChatConversationQueryInput,
): ChatConversationList {
  const buckets = buildDemoBuckets(mails, contacts, accounts, query);
  const allItems = [...buckets.values()].map((b) => b.item);
  const tab = query.tab ?? "all";
  const kw = (query.keyword ?? "").trim().toLowerCase();

  let directCount = 0;
  let groupCount = 0;
  let automatedCount = 0;
  let automatedUnread = 0;
  const autoNames: string[] = [];

  for (const it of allItems) {
    if (it.kind === "group") groupCount += 1;
    else if (it.kind === "automated") {
      automatedCount += 1;
      automatedUnread += it.unreadCount;
      if (autoNames.length < 3) autoNames.push(it.displayName);
    } else directCount += 1;
  }

  let items = allItems.filter((it) => {
    if (tab === "people" && it.kind === "automated") return false;
    if (tab !== "all" && tab !== "people" && it.kind !== tab) return false;
    if (!kw) return true;
    const hay = [
      it.displayName,
      it.primaryEmail,
      it.latestSubject,
      it.snippet,
      it.subtitle ?? "",
      ...it.alternateEmails,
    ]
      .join(" ")
      .toLowerCase();
    return hay.includes(kw);
  });

  items = items.sort((a, b) => {
    if (query.vipBoost && Boolean(a.vip) !== Boolean(b.vip)) {
      return a.vip ? -1 : 1;
    }
    return b.lastMsgAtUnixMs - a.lastMsgAtUnixMs;
  });

  const vipPins = contacts
    .filter((c) => c.vip && !c.blocked)
    .map((c) => {
      const peerKey = `contact:${c.id}`;
      return {
        peerKey,
        contactId: c.id,
        displayName: c.name,
        primaryEmail: c.email,
        avatarText: c.avatarText,
        avatarTone: c.avatarTone,
        unreadCount: buckets.get(peerKey)?.item.unreadCount ?? 0,
      };
    });

  return {
    vipPins,
    items,
    directCount,
    groupCount,
    automatedCount,
    automatedUnread,
    automatedPreview: autoNames.join(" · "),
  };
}

export function buildDemoChatDetail(
  peerKey: string,
  mails: MailItem[],
  contacts: ContactItem[],
  accounts: EmailAccount[],
  accountIds?: string[],
): ChatConversationDetail | null {
  const buckets = buildDemoBuckets(mails, contacts, accounts, { accountIds });
  const bucket = buckets.get(peerKey);
  if (!bucket) {
    if (peerKey.startsWith("contact:")) {
      const cid = peerKey.slice("contact:".length);
      const c = contacts.find((x) => x.id === cid);
      if (!c) return null;
      return {
        conversation: {
          peerKey,
          kind: "direct",
          contactId: c.id,
          displayName: c.name,
          subtitle: c.company || c.email,
          primaryEmail: c.email,
          alternateEmails: c.alternateEmails ?? [],
          avatarText: c.avatarText,
          avatarTone: c.avatarTone,
          participantCount: 2,
          accountIds: [],
          accountTags: [],
          latestMailId: "",
          latestDirection: "in",
          latestSubject: "",
          snippet: "",
          timeText: "",
          lastMsgAtUnixMs: 0,
          unreadCount: 0,
          totalCount: 0,
          vip: c.vip,
        },
        company: c.company,
        title: c.title,
        groups: c.groups,
        participants: [],
        topics: [],
        messages: [],
        sharedAttachments: [],
        defaultAccountId: accounts[0]?.id ?? "acc-gmail",
        defaultReplyMailId: "",
      };
    }
    return null;
  }

  const sorted = [...bucket.bubbles].sort(
    (a, b) => a.sentAtUnixMs - b.sentAtUnixMs,
  );
  const extras = buildDemoTopicsAndExtras(
    sorted,
    contacts,
    accounts,
    bucket.item.primaryEmail,
  );
  const last = sorted[sorted.length - 1];

  return {
    conversation: bucket.item,
    company: bucket.contact?.company,
    title: bucket.contact?.title,
    groups: bucket.contact?.groups ?? [],
    participants: bucket.members,
    topics: extras.topics,
    messages: sorted,
    sharedAttachments: extras.sharedAttachments,
    pendingReply:
      bucket.item.kind === "automated" ? undefined : extras.pendingReply,
    groupSuggestion:
      bucket.item.kind === "direct" ? extras.groupSuggestion : undefined,
    defaultAccountId: last?.accountId ?? accounts[0]?.id ?? "acc-gmail",
    defaultReplyMailId: last?.id ?? "",
  };
}
