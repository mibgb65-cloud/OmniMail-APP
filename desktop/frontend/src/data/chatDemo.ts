import type { EmailAccount } from "../types/account";
import type {
  ChatConversationKind,
  ChatConversationQueryInput,
} from "../types/chat";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import {
  finalizeDemoBuckets,
  makeDemoBubble,
  mergeDemoBubbleIntoBucket,
  type DemoBucket,
} from "./chatDemoBubbleFactory.ts";
import {
  cleanDemoLine,
  deriveDemoBadge,
  extractDemoEmailList,
  isAutomatedDemoSender,
  normalizeSubjectTopic,
} from "./chatDemoHelpers.ts";

export function buildDemoBuckets(
  mails: MailItem[],
  contacts: ContactItem[],
  accounts: EmailAccount[],
  query: ChatConversationQueryInput,
): Map<string, DemoBucket> {
  const selfEmails = new Set(accounts.map((a) => a.email.toLowerCase()));
  const emailToContact = new Map<string, ContactItem>();
  for (const c of contacts) {
    emailToContact.set(c.email.toLowerCase(), c);
    for (const al of c.alternateEmails ?? []) {
      emailToContact.set(al.toLowerCase(), c);
    }
  }

  const scoped = mails.filter((m) => {
    if (m.folder === "drafts") return false;
    if (query.folder === "trash" || query.folder === "spam") {
      return m.folder === query.folder;
    }
    if (m.folder === "trash" || m.folder === "spam") return false;
    if (query.accountIds?.length && !query.accountIds.includes(m.accountId)) {
      return false;
    }
    if (
      query.labelIds?.length &&
      !query.labelIds.some((id) => m.labels.includes(id))
    ) {
      return false;
    }
    return true;
  });

  const buckets = new Map<string, DemoBucket>();
  scoped.forEach((m, idx) => {
    const sLow = m.senderEmail.trim().toLowerCase();
    const isOut =
      m.folder === "sent" ||
      m.folder === "outbox" ||
      m.folder === "scheduled" ||
      selfEmails.has(sLow);
    const lastMsg = m.messages[m.messages.length - 1];
    const rawParas = lastMsg?.bodyParagraphs ?? [m.snippet];
    const autoSig = isAutomatedDemoSender(sLow, rawParas, lastMsg?.bodyHtml);
    const allAddrs = [
      { name: m.senderName, email: sLow },
      ...extractDemoEmailList(m.recipients),
      ...extractDemoEmailList(m.cc),
    ].filter((a) => a.email && !selfEmails.has(a.email));

    const uniqPeers = new Map<
      string,
      { name: string; email: string; contact?: ContactItem }
    >();
    for (const a of allAddrs) {
      const c = emailToContact.get(a.email);
      const k = c ? `contact:${c.id}` : `email:${a.email}`;
      if (!uniqPeers.has(k)) {
        uniqPeers.set(k, {
          name: c?.name ?? a.name,
          email: c?.email ?? a.email,
          contact: c,
        });
      }
    }
    const peers = [...uniqPeers.entries()];
    const tid = m.threadId ?? `thr-${m.id}`;
    const isGroup = peers.length >= 2 && !autoSig;
    const firstPeer = peers[0]?.[1];
    const peerKey = isGroup
      ? `group:${tid}`
      : (peers[0]?.[0] ?? `email:${sLow || "self"}`);
    const baseKind: ChatConversationKind = isGroup
      ? "group"
      : !isOut && autoSig && !firstPeer?.contact?.vip
        ? "automated"
        : "direct";

    const ts = m.receivedAtUnixMs ?? Date.now() - idx * 60_000;
    const normTopic = normalizeSubjectTopic(m.subject);
    const senderBadge = deriveDemoBadge(
      sLow,
      m.senderName,
      contacts,
      selfEmails,
    );
    const bubble = makeDemoBubble(
      m,
      tid,
      sLow,
      isOut,
      normTopic,
      ts,
      senderBadge,
      baseKind,
      firstPeer?.contact?.email,
    );

    const existing = buckets.get(peerKey);
    const memberBadges = peers.map(([, p]) =>
      deriveDemoBadge(p.email, p.name, contacts, selfEmails),
    );
    if (!existing) {
      buckets.set(peerKey, {
        contact: firstPeer?.contact,
        hasOutgoing: isOut,
        hasAutoSignal: baseKind === "automated",
        members: memberBadges,
        bubbles: [bubble],
        item: {
          peerKey,
          kind: baseKind,
          contactId: firstPeer?.contact?.id,
          threadId: isGroup ? tid : undefined,
          displayName: isGroup
            ? normTopic
            : firstPeer?.name || senderBadge.name,
          subtitle: isGroup
            ? memberBadges.map((b) => b.name).join("、")
            : firstPeer?.contact?.company || firstPeer?.email || sLow,
          primaryEmail: firstPeer?.email ?? sLow,
          alternateEmails: firstPeer?.contact?.alternateEmails ?? [],
          avatarText: isGroup
            ? (normTopic[0] ?? "G").toUpperCase()
            : (memberBadges[0]?.avatarText ?? senderBadge.avatarText),
          avatarTone: memberBadges[0]?.avatarTone ?? senderBadge.avatarTone,
          groupAvatars: isGroup ? memberBadges.slice(0, 4) : undefined,
          participantCount: Math.max(2, peers.length + 1),
          accountIds: [m.accountId],
          accountTags: m.accountTag ? [m.accountTag] : [],
          latestMailId: m.id,
          latestDirection: bubble.direction,
          latestSubject: m.subject,
          snippet: bubble.cleanParagraphs[0] || cleanDemoLine(m.snippet),
          timeText: m.timeText,
          lastMsgAtUnixMs: ts,
          unreadCount: m.unread ? 1 : 0,
          totalCount: 1,
          vip: firstPeer?.contact?.vip,
          starred: m.starred,
          hasAttachment: m.attachments.length > 0,
        },
      });
    } else {
      mergeDemoBubbleIntoBucket(existing, m, bubble, isOut, baseKind, ts);
    }
  });

  finalizeDemoBuckets(buckets);
  return buckets;
}
