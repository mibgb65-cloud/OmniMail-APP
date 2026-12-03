import {
  useCallback,
  useRef,
  useState,
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
} from "react";
import { chatApi } from "../services/backendClient";
import type { ChatConversationDetail } from "../types/chat";
import { prependOlderChatPage } from "./chatDetailMerge";

interface ChatDetailPagingParams {
  selectedPeerKey: string;
  selectedPeerRef: MutableRefObject<string>;
  accountIds: string[];
  detail: ChatConversationDetail | null;
  detailSeqRef: MutableRefObject<number>;
  setDetail: Dispatch<SetStateAction<ChatConversationDetail | null>>;
}

export function useChatDetailPaging({
  selectedPeerKey,
  selectedPeerRef,
  accountIds,
  detail,
  detailSeqRef,
  setDetail,
}: ChatDetailPagingParams) {
  const [loadingOlder, setLoadingOlder] = useState(false);
  const inFlightRef = useRef(false);

  const hasMoreOlder = Boolean(
    selectedPeerKey &&
    detail &&
    detail.conversation.peerKey === selectedPeerKey &&
    detail.hasMoreOlder &&
    detail.nextBeforeCursor,
  );

  const loadOlderMessages = useCallback(async () => {
    if (
      !selectedPeerKey ||
      !detail ||
      detail.conversation.peerKey !== selectedPeerKey ||
      !detail.hasMoreOlder ||
      !detail.nextBeforeCursor ||
      inFlightRef.current
    ) {
      return;
    }

    const peerKey = selectedPeerKey;
    const seq = detailSeqRef.current;
    const beforeCursor = detail.nextBeforeCursor;
    inFlightRef.current = true;
    setLoadingOlder(true);
    try {
      const page = await chatApi.getConversationPage({
        peerKey,
        accountIds,
        beforeCursor,
        limit: 30,
      });
      // 双重校验 peerKey 与 detailSeq，避免快切联系人时旧历史页串入新会话
      if (seq !== detailSeqRef.current || selectedPeerRef.current !== peerKey) {
        return;
      }
      setDetail((prev) => prependOlderChatPage(prev, peerKey, page));
    } catch {
      // 忽略瞬时失败，保留 hasMoreOlder 允许用户重试
    } finally {
      inFlightRef.current = false;
      setLoadingOlder(false);
    }
  }, [
    accountIds,
    detail,
    detailSeqRef,
    selectedPeerKey,
    selectedPeerRef,
    setDetail,
  ]);

  return { loadingOlder, hasMoreOlder, loadOlderMessages };
}
