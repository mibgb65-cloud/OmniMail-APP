import { useCallback, useLayoutEffect, useRef } from "react";
import type { ChatBubble } from "../../../types/chat";

interface ScrollSnapshot {
  peerKey: string;
  firstId: string;
  lastId: string;
  count: number;
}

interface ChatStreamScrollParams {
  peerKey: string;
  messages: ChatBubble[];
  hasMoreOlder: boolean;
  loadingOlder: boolean;
  onLoadOlder: () => Promise<void>;
}

export function useChatStreamScroll({
  peerKey,
  messages,
  hasMoreOlder,
  loadingOlder,
  onLoadOlder,
}: ChatStreamScrollParams) {
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const prevSnapRef = useRef<ScrollSnapshot | null>(null);
  const initializedPeerRef = useRef("");
  const prependAnchorRef = useRef<{
    scrollTop: number;
    scrollHeight: number;
  } | null>(null);
  const lastScrollRef = useRef({
    scrollTop: 0,
    scrollHeight: 0,
    nearBottom: true,
  });

  const firstId = messages[0]?.id ?? "";
  const lastMsg = messages[messages.length - 1];
  const lastId = lastMsg?.id ?? "";
  const lastDirection = lastMsg?.direction ?? "in";
  const count = messages.length;

  const capturePrependAnchor = useCallback(() => {
    const el = scrollRef.current;
    if (!el) return;
    prependAnchorRef.current = {
      scrollTop: el.scrollTop,
      scrollHeight: el.scrollHeight,
    };
  }, []);

  const triggerLoadOlder = useCallback(() => {
    capturePrependAnchor();
    void onLoadOlder();
  }, [capturePrependAnchor, onLoadOlder]);

  useLayoutEffect(() => {
    const el = scrollRef.current;
    if (!el || !peerKey) return;

    const prev = prevSnapRef.current;
    if (!prev || prev.peerKey !== peerKey || prev.count === 0) {
      el.scrollTop = el.scrollHeight;
      prependAnchorRef.current = null;
      initializedPeerRef.current = peerKey;
    } else if (
      count > prev.count &&
      firstId !== prev.firstId &&
      lastId === prev.lastId
    ) {
      // 向上加载前置插入更早历史消息：按新增高度补偿 scrollTop，保持当前阅读位置不跳动
      const anchor = prependAnchorRef.current ?? lastScrollRef.current;
      const heightDelta = Math.max(0, el.scrollHeight - anchor.scrollHeight);
      el.scrollTop = anchor.scrollTop + heightDelta;
      prependAnchorRef.current = null;
    } else if (lastId && lastId !== prev.lastId) {
      if (lastScrollRef.current.nearBottom || lastDirection === "out") {
        el.scrollTop = el.scrollHeight;
      }
    }

    prevSnapRef.current = { peerKey, firstId, lastId, count };
    lastScrollRef.current = {
      scrollTop: el.scrollTop,
      scrollHeight: el.scrollHeight,
      nearBottom: el.scrollHeight - el.scrollTop - el.clientHeight <= 80,
    };
  }, [count, firstId, lastDirection, lastId, peerKey]);

  const handleScroll = useCallback(() => {
    const el = scrollRef.current;
    if (!el) return;
    lastScrollRef.current = {
      scrollTop: el.scrollTop,
      scrollHeight: el.scrollHeight,
      nearBottom: el.scrollHeight - el.scrollTop - el.clientHeight <= 80,
    };
    if (
      initializedPeerRef.current === peerKey &&
      el.scrollHeight > el.clientHeight &&
      el.scrollTop < 40 &&
      hasMoreOlder &&
      !loadingOlder
    ) {
      triggerLoadOlder();
    }
  }, [hasMoreOlder, loadingOlder, peerKey, triggerLoadOlder]);

  return { scrollRef, handleScroll, triggerLoadOlder };
}
