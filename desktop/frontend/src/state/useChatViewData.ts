import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { chatApi } from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type { ChatConversationDetail, ChatTabId } from "../types/chat";
import type { FolderId, MailItem } from "../types/mail";
import type { ContactItem } from "../types/workspace";
import {
  EMPTY_CHAT_LIST,
  mergeIncrementalChatDetail,
  resolveSelectedPeerKey,
  syncConversationReadOnOpen,
} from "./chatDetailMerge";
import { isWailsDesktop } from "./storageHelpers";
import { useChatDeltaRefresh } from "./useChatDeltaRefresh";
import { useChatDetailPaging } from "./useChatDetailPaging";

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
  mailDeltaTick?: number;
  blockRemoteImages?: boolean;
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
  mailDeltaTick = 0,
  blockRemoteImages,
  markMailRead,
}: ChatViewDataParams) {
  const [listData, setListData] = useState(EMPTY_CHAT_LIST);
  const [selectedPeerKey, setSelectedPeerKey] = useState("");
  const [detail, setDetail] = useState<ChatConversationDetail | null>(null);
  const [loadingList, setLoadingList] = useState(false);
  const [listLoadedOnce, setListLoadedOnce] = useState(false);
  const [loadingDetail, setLoadingDetail] = useState(false);
  const reqSeqRef = useRef(0);
  const detailSeqRef = useRef(0);
  const selectedPeerRef = useRef(selectedPeerKey);
  const demoFallbackRef = useRef({ mails, contacts, accounts });

  useLayoutEffect(() => {
    demoFallbackRef.current = { mails, contacts, accounts };
    selectedPeerRef.current = selectedPeerKey;
  }, [accounts, contacts, mails, selectedPeerKey]);

  const accountIds = useMemo(
    () => (activeAccountId ? [activeAccountId] : []),
    [activeAccountId],
  );
  const labelIds = useMemo(
    () => (activeLabelId ? [activeLabelId] : []),
    [activeLabelId],
  );
  const demoDepsKey = useMemo(
    () => (isWailsDesktop() ? null : { mails, contacts, accounts }),
    [accounts, contacts, mails],
  );

  const reloadList = useCallback(async () => {
    const seq = ++reqSeqRef.current;
    setLoadingList(true);
    try {
      const next = await chatApi.listConversations(
        {
          keyword: searchQuery,
          accountIds,
          folder: activeFolder,
          labelIds,
          tab: activeTab,
          vipBoost: vipPinBoost,
        },
        demoFallbackRef.current,
      );
      if (seq !== reqSeqRef.current) return;
      setListData(next);
      setSelectedPeerKey((prev) =>
        resolveSelectedPeerKey(prev, next, activeTab),
      );
    } finally {
      if (seq === reqSeqRef.current) {
        setLoadingList(false);
        setListLoadedOnce(true);
      }
    }
  }, [accountIds, activeFolder, activeTab, labelIds, searchQuery, vipPinBoost]);

  const reloadDetail = useCallback(
    async (targetKey: string, preserveOlder = false) => {
      if (!targetKey) return;
      const seq = ++detailSeqRef.current;
      if (!preserveOlder) setLoadingDetail(true);
      try {
        const next = await chatApi.getConversationDetail(
          targetKey,
          accountIds,
          demoFallbackRef.current,
        );
        if (seq !== detailSeqRef.current) return;
        setDetail((prev) =>
          mergeIncrementalChatDetail(prev, next, preserveOlder),
        );
      } finally {
        if (seq === detailSeqRef.current) setLoadingDetail(false);
      }
    },
    [accountIds],
  );

  useEffect(() => {
    if (!enabled) return;
    void Promise.resolve().then(() => reloadList());
  }, [enabled, reloadList]);

  useEffect(() => {
    if (!enabled || !selectedPeerKey) return;
    void Promise.resolve().then(() => reloadDetail(selectedPeerKey, false));
  }, [enabled, reloadDetail, selectedPeerKey]);

  const reloadAllChat = useCallback(async () => {
    await reloadList();
    const peerKey = selectedPeerRef.current;
    if (peerKey) await reloadDetail(peerKey, true);
  }, [reloadDetail, reloadList]);

  useChatDeltaRefresh({
    enabled,
    mailDeltaTick,
    blockRemoteImages,
    demoDepsKey,
    onRefresh: () => void reloadAllChat(),
    onPolicyRefresh: () => {
      if (selectedPeerRef.current)
        void reloadDetail(selectedPeerRef.current, false);
    },
  });

  const paging = useChatDetailPaging({
    selectedPeerKey,
    selectedPeerRef,
    accountIds,
    detail,
    detailSeqRef,
    setDetail,
  });

  const openConversation = useCallback(
    (peerKey: string) => {
      setSelectedPeerKey(peerKey);
      syncConversationReadOnOpen({
        peerKey,
        listData,
        accountIds,
        demoFallback: demoFallbackRef.current,
        reloadList,
        markMailRead,
      });
    },
    [accountIds, listData, markMailRead, reloadList],
  );

  return {
    listData,
    selectedPeerKey,
    setSelectedPeerKey,
    openConversation,
    detail: selectedPeerKey ? detail : null,
    loadingList,
    listLoadedOnce,
    loadingDetail,
    ...paging,
    reloadAllChat,
  };
}
