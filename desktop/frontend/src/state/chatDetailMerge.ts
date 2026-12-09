import {
  chatApi,
  type ChatConversationPageResult,
} from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type {
  ChatBubble,
  ChatConversationDetail,
  ChatConversationList,
} from "../types/chat";
import type { MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import { isWailsDesktop } from "./storageHelpers";

export const EMPTY_CHAT_LIST: ChatConversationList = {
  vipPins: [],
  items: [],
  directCount: 0,
  groupCount: 0,
  automatedCount: 0,
  automatedUnread: 0,
  automatedPreview: "",
};

function sortBubblesAscending(
  items: ChatBubble[],
  orderIds?: readonly string[],
): ChatBubble[] {
  const orderMap = orderIds
    ? new Map(orderIds.map((id, idx) => [id, idx]))
    : null;
  return items.sort((a, b) => {
    if (orderMap) {
      const idxA = orderMap.get(a.id);
      const idxB = orderMap.get(b.id);
      if (idxA !== undefined && idxB !== undefined && idxA !== idxB) {
        return idxA - idxB;
      }
    }
    if (a.sentAtUnixMs !== b.sentAtUnixMs) {
      return a.sentAtUnixMs - b.sentAtUnixMs;
    }
    return a.id.localeCompare(b.id);
  });
}

export function mergeChatBubblesAscending(
  older: ChatBubble[],
  newer: ChatBubble[],
  orderIds?: readonly string[],
): ChatBubble[] {
  const byId = new Map<string, ChatBubble>();
  for (const item of older) {
    byId.set(item.id, item);
  }
  for (const item of newer) {
    const existing = byId.get(item.id);
    if (existing && !item.bodyHtml && existing.bodyHtml) {
      byId.set(item.id, {
        ...item,
        bodyHtml: existing.bodyHtml,
        hasBodyHtml: true,
      });
    } else {
      byId.set(item.id, item);
    }
  }
  return sortBubblesAscending([...byId.values()], orderIds);
}

export function mergeIncrementalChatDetail(
  prev: ChatConversationDetail | null,
  fresh: ChatConversationDetail | null,
  preserveLoadedOlder: boolean,
): ChatConversationDetail | null {
  if (!fresh) return null;
  if (
    !preserveLoadedOlder ||
    !prev ||
    prev.conversation.peerKey !== fresh.conversation.peerKey ||
    prev.messages.length === 0
  ) {
    return fresh;
  }

  const freshIds = new Set(fresh.messages.map((m) => m.id));
  const aliveSet = fresh.allMessageIds ? new Set(fresh.allMessageIds) : null;
  const earliestFreshTs = fresh.messages[0]?.sentAtUnixMs ?? Infinity;
  const carriedOlder = prev.messages.filter((m) => {
    if (freshIds.has(m.id)) return false;
    // 若后端返回权威存活列表 allMessageIds，严格剔除已撤回/已删除的历史气泡
    if (aliveSet) return aliveSet.has(m.id);
    return m.sentAtUnixMs <= earliestFreshTs;
  });
  if (carriedOlder.length === 0) {
    return fresh;
  }

  const merged = mergeChatBubblesAscending(
    carriedOlder,
    fresh.messages,
    fresh.allMessageIds,
  );
  const totalCount = fresh.allMessageIds
    ? fresh.allMessageIds.length
    : Math.max(fresh.totalMessageCount ?? 0, merged.length);
  return {
    ...fresh,
    messages: merged,
    hasMoreOlder: fresh.allMessageIds
      ? Boolean(prev.hasMoreOlder && merged.length < totalCount)
      : prev.hasMoreOlder,
    nextBeforeCursor: prev.nextBeforeCursor,
    totalMessageCount: totalCount,
  };
}

export function prependOlderChatPage(
  prev: ChatConversationDetail | null,
  peerKey: string,
  page: ChatConversationPageResult,
): ChatConversationDetail | null {
  if (!prev || prev.conversation.peerKey !== peerKey) return prev;
  const merged = mergeChatBubblesAscending(
    page.messages,
    prev.messages,
    prev.allMessageIds,
  );
  return {
    ...prev,
    messages: merged,
    hasMoreOlder: page.hasMoreOlder,
    nextBeforeCursor: page.nextBeforeCursor,
    totalMessageCount: Math.max(
      page.totalMessageCount,
      prev.totalMessageCount ?? 0,
      merged.length,
    ),
  };
}

export function resolveSelectedPeerKey(
  prev: string,
  next: ChatConversationList,
  activeTab: string,
): string {
  const inItems = Boolean(prev && next.items.some((it) => it.peerKey === prev));
  const inVip = Boolean(
    (activeTab === "all" || activeTab === "people" || activeTab === "direct") &&
    prev &&
    next.vipPins.some((p) => p.peerKey === prev),
  );
  return inItems || inVip ? prev : (next.items[0]?.peerKey ?? "");
}

export function syncConversationReadOnOpen(params: {
  peerKey: string;
  listData: ChatConversationList;
  accountIds: string[];
  demoFallback: {
    mails: MailItem[];
    contacts: ContactItem[];
    accounts: EmailAccount[];
  };
  reloadList: () => Promise<void>;
  markMailRead: (ids: string[], unread: boolean) => unknown;
}) {
  const {
    peerKey,
    listData,
    accountIds,
    demoFallback,
    reloadList,
    markMailRead,
  } = params;
  const item = listData.items.find((it) => it.peerKey === peerKey);
  const vipUnread =
    listData.vipPins.find((p) => p.peerKey === peerKey)?.unreadCount ?? 0;
  if ((item?.unreadCount ?? vipUnread) <= 0) return;

  if (isWailsDesktop()) {
    void chatApi
      .markConversationRead(peerKey, accountIds)
      .then(() => reloadList());
    return;
  }
  void chatApi
    .getConversationDetail(peerKey, accountIds, demoFallback)
    .then((d) => {
      const unreadIds = (d?.messages ?? [])
        .filter((m) => m.unread)
        .map((m) => m.id);
      if (unreadIds.length > 0) void markMailRead(unreadIds, false);
    });
}
