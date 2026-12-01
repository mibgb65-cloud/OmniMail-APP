import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { chatApi } from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type {
  ChatConversationDetail,
  ChatConversationList,
  ChatTabId,
} from "../types/chat";
import type { FolderId, MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import { isWailsDesktop } from "./storageHelpers";

const EMPTY_LIST: ChatConversationList = {
  vipPins: [],
  items: [],
  directCount: 0,
  groupCount: 0,
  automatedCount: 0,
  automatedUnread: 0,
  automatedPreview: "",
};

interface ChatViewDataParams {
  enabled: boolean;
  activeTab: ChatTabId;
  vipPinBoost: boolean;
  searchQuery: string;
  activeAccountId: string | null;
  activeFolder: FolderId;
  activeLabelId: string | null;
  mails: MailItem[];
  contacts: ContactItem[];
  accounts: EmailAccount[];
  markMailRead: (ids: string[], unread: boolean) => unknown;
}

export function useChatViewData({
  enabled,
  activeTab,
  vipPinBoost,
  searchQuery,
  activeAccountId,
  activeFolder,
  activeLabelId,
  mails,
  contacts,
  accounts,
  markMailRead,
}: ChatViewDataParams) {
  const [listData, setListData] = useState<ChatConversationList>(EMPTY_LIST);
  const [selectedPeerKey, setSelectedPeerKey] = useState("");
  const [detail, setDetail] = useState<ChatConversationDetail | null>(null);
  const [loadingList, setLoadingList] = useState(false);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const reqSeqRef = useRef(0);
  const detailSeqRef = useRef(0);

  const accountIds = useMemo(
    () => (activeAccountId ? [activeAccountId] : []),
    [activeAccountId],
  );
  const labelIds = useMemo(
    () => (activeLabelId ? [activeLabelId] : []),
    [activeLabelId],
  );
  const demoFallback = useMemo(
    () => ({ mails, contacts, accounts }),
    [accounts, contacts, mails],
  );

  const reloadList = useCallback(() => {
    const seq = ++reqSeqRef.current;
    return Promise.resolve()
      .then(() => {
        setLoadingList(true);
        return chatApi.listConversations(
          {
            keyword: searchQuery,
            accountIds,
            folder: activeFolder,
            labelIds,
            tab: activeTab,
            vipBoost: vipPinBoost,
          },
          demoFallback,
        );
      })
      .then((next) => {
        if (seq !== reqSeqRef.current) return;
        setListData(next);
        setSelectedPeerKey((prev) => {
          if (prev && next.items.some((it) => it.peerKey === prev)) return prev;
          if (
            activeTab === "direct" &&
            prev &&
            next.vipPins.some((p) => p.peerKey === prev)
          )
            return prev;
          return next.items[0]?.peerKey ?? "";
        });
      })
      .finally(() => {
        if (seq === reqSeqRef.current) setLoadingList(false);
      });
  }, [
    accountIds,
    activeFolder,
    activeTab,
    demoFallback,
    labelIds,
    searchQuery,
    vipPinBoost,
  ]);

  const reloadDetail = useCallback(
    (targetKey: string) => {
      if (!targetKey) return Promise.resolve();
      const seq = ++detailSeqRef.current;
      return Promise.resolve()
        .then(() => {
          setLoadingDetail(true);
          return chatApi.getConversationDetail(
            targetKey,
            accountIds,
            demoFallback,
          );
        })
        .then((next) => {
          if (seq === detailSeqRef.current) setDetail(next);
        })
        .finally(() => {
          if (seq === detailSeqRef.current) setLoadingDetail(false);
        });
    },
    [accountIds, demoFallback],
  );

  useEffect(() => {
    if (enabled) void reloadList();
  }, [enabled, reloadList]);

  useEffect(() => {
    if (enabled && selectedPeerKey) void reloadDetail(selectedPeerKey);
  }, [enabled, reloadDetail, selectedPeerKey]);

  const openConversation = useCallback(
    (peerKey: string) => {
      setSelectedPeerKey(peerKey);
      const item = listData.items.find((it) => it.peerKey === peerKey);
      const vipUnread =
        listData.vipPins.find((p) => p.peerKey === peerKey)?.unreadCount ?? 0;
      if ((item?.unreadCount ?? vipUnread) <= 0) return;

      if (isWailsDesktop()) {
        void chatApi
          .markConversationRead(peerKey, accountIds)
          .then(() => reloadList());
      } else {
        void chatApi
          .getConversationDetail(peerKey, accountIds, demoFallback)
          .then((d) => {
            const unreadIds = (d?.messages ?? [])
              .filter((m) => m.unread)
              .map((m) => m.id);
            if (unreadIds.length > 0) void markMailRead(unreadIds, false);
          });
      }
    },
    [
      accountIds,
      demoFallback,
      listData.items,
      listData.vipPins,
      markMailRead,
      reloadList,
    ],
  );
  const reloadAllChat = useCallback(async () => {
    await reloadList();
    if (selectedPeerKey) await reloadDetail(selectedPeerKey);
  }, [reloadDetail, reloadList, selectedPeerKey]);

  return {
    listData,
    selectedPeerKey,
    setSelectedPeerKey,
    openConversation,
    detail: selectedPeerKey ? detail : null,
    loadingList,
    loadingDetail,
    reloadAllChat,
  };
}
