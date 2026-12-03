import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { chatApi } from "../services/backendClient";
import type { ChatBubble } from "../types/chat";
import type { MailItem } from "../types/mail";
import {
  MAX_CHAT_HTML_CACHE,
  findDemoFallbackHtml,
  setBoundedRecord,
} from "./chatHtmlCacheUtils";
import { isWailsDesktop } from "./storageHelpers";

export { MAX_CHAT_HTML_CACHE, setBoundedRecord };

export interface BubbleRemoteImageFlags {
  hasRemoteImages: boolean;
  remoteImagesAllowed: boolean;
}

export function useChatBubbleHtmlCache(
  profileId: string,
  blockRemoteImages = true,
  fallbackMails?: readonly MailItem[],
  activeMailIds?: ReadonlySet<string>,
) {
  const cacheScopeKey = `${profileId}:${Boolean(blockRemoteImages)}`;
  const [prevScopeKey, setPrevScopeKey] = useState(cacheScopeKey);
  const [lazyHtmlByMailId, setLazyHtmlByMailId] = useState<
    Record<string, string>
  >({});
  const [lazyRemoteFlagsByMailId, setLazyRemoteFlagsByMailId] = useState<
    Record<string, BubbleRemoteImageFlags>
  >({});
  const [loadingHtmlMailIds, setLoadingHtmlMailIds] = useState<
    Record<string, boolean>
  >({});

  const inFlightRef = useRef<Map<string, Promise<string>>>(new Map());
  const lazyHtmlRef = useRef(lazyHtmlByMailId);
  const scopeKeyRef = useRef(cacheScopeKey);
  const scopeGenRef = useRef(0);
  const fallbackMailsRef = useRef(fallbackMails);
  const activeIdsRef = useRef(activeMailIds);

  if (prevScopeKey !== cacheScopeKey) {
    setPrevScopeKey(cacheScopeKey);
    setLazyHtmlByMailId({});
    setLazyRemoteFlagsByMailId({});
    setLoadingHtmlMailIds({});
  }

  useLayoutEffect(() => {
    if (scopeKeyRef.current !== cacheScopeKey) {
      scopeGenRef.current += 1;
      inFlightRef.current.clear();
      scopeKeyRef.current = cacheScopeKey;
    }
    lazyHtmlRef.current = lazyHtmlByMailId;
    fallbackMailsRef.current = fallbackMails;
    activeIdsRef.current = activeMailIds;
  }, [activeMailIds, cacheScopeKey, fallbackMails, lazyHtmlByMailId]);

  const ensureBubbleHtml = useCallback(
    async (bubble: ChatBubble, unlockedHtml?: string): Promise<string> => {
      if (unlockedHtml) return unlockedHtml;
      if (bubble.bodyHtml) return bubble.bodyHtml;
      const mailId = bubble.id;
      if (!mailId || !bubble.hasBodyHtml) return "";

      const cached = lazyHtmlRef.current[mailId];
      if (cached) return cached;

      const existing = inFlightRef.current.get(mailId);
      if (existing) return existing;

      const requestGen = scopeGenRef.current;
      const fallbackHtml = isWailsDesktop()
        ? ""
        : findDemoFallbackHtml(fallbackMailsRef.current, mailId);
      setLoadingHtmlMailIds((prev) => ({ ...prev, [mailId]: true }));
      const promise = chatApi
        .getBubbleHtml(mailId, fallbackHtml)
        .then((res) => {
          if (scopeGenRef.current !== requestGen) return "";
          const html = res.bodyHtml || "";
          if (html) {
            setLazyHtmlByMailId((prev) =>
              setBoundedRecord(
                prev,
                mailId,
                html,
                MAX_CHAT_HTML_CACHE,
                activeIdsRef.current,
              ),
            );
          }
          setLazyRemoteFlagsByMailId((prev) =>
            setBoundedRecord(
              prev,
              mailId,
              {
                hasRemoteImages: res.hasRemoteImages,
                remoteImagesAllowed: res.remoteImagesAllowed,
              },
              MAX_CHAT_HTML_CACHE,
              activeIdsRef.current,
            ),
          );
          return html;
        })
        .catch(() => "")
        .finally(() => {
          if (scopeGenRef.current === requestGen) {
            inFlightRef.current.delete(mailId);
            setLoadingHtmlMailIds((prev) => ({ ...prev, [mailId]: false }));
          }
        });

      inFlightRef.current.set(mailId, promise);
      return promise;
    },
    [],
  );

  return {
    htmlCacheScopeKey: cacheScopeKey,
    lazyHtmlByMailId,
    lazyRemoteFlagsByMailId,
    loadingHtmlMailIds,
    ensureBubbleHtml,
  };
}

// 同一气泡在同一缓存作用域下最多自动拉取一次，绝不因缓存淘汰陷入死循环重拉
export function useAutoBubbleHtml(params: {
  bubble: ChatBubble;
  isRichMode: boolean;
  hasHtml: boolean;
  cacheScopeKey: string;
  ensureBubbleHtml?: (bubble: ChatBubble) => Promise<string>;
}) {
  const { bubble, isRichMode, hasHtml, cacheScopeKey, ensureBubbleHtml } =
    params;
  const autoFetchedScopeRef = useRef("");
  const latestRef = useRef({ bubble, ensureBubbleHtml });
  useLayoutEffect(() => {
    latestRef.current = { bubble, ensureBubbleHtml };
  }, [bubble, ensureBubbleHtml]);

  useEffect(() => {
    const scopeToken = `${bubble.id}|${cacheScopeKey}`;
    if (
      !isRichMode ||
      !hasHtml ||
      latestRef.current.bubble.bodyHtml ||
      autoFetchedScopeRef.current === scopeToken
    ) {
      return;
    }
    autoFetchedScopeRef.current = scopeToken;
    void latestRef.current.ensureBubbleHtml?.(latestRef.current.bubble);
  }, [bubble.id, cacheScopeKey, hasHtml, isRichMode]);
}
