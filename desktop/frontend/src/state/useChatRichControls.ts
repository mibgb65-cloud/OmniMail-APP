import { useCallback, useState } from "react";
import { t } from "../i18n";
import { chatApi, mailApi, parseBackendError } from "../services/backendClient";
import type { ChatBubble, ChatTabId } from "../types/chat";
import { isWailsDesktop } from "./storageHelpers";
import {
  MAX_CHAT_HTML_CACHE,
  setBoundedRecord,
  useChatBubbleHtmlCache,
} from "./useChatBubbleHtmlCache";
import type { useMailStore } from "./useMailStore";
import type { useToasts } from "./useToasts";

interface RichControlsParams {
  profileId?: string;
  blockRemoteImages?: boolean;
  activeMailIds?: ReadonlySet<string>;
  activeTab: ChatTabId;
  setActiveTab: (tab: ChatTabId) => void;
  setSelectedPeerKey: (key: string) => void;
  mailStore: ReturnType<typeof useMailStore>;
  toastStore: ReturnType<typeof useToasts>;
  reloadAllChat: () => Promise<void>;
}

export function useChatRichControls({
  profileId = "default",
  blockRemoteImages = true,
  activeMailIds,
  activeTab,
  setActiveTab,
  setSelectedPeerKey,
  mailStore,
  toastStore,
  reloadAllChat,
}: RichControlsParams) {
  const [prevProfileId, setPrevProfileId] = useState(profileId);
  const [htmlModeOverride, setHtmlModeOverride] = useState<
    Record<string, "html" | "plain">
  >({});
  const [unlockedHtmlByMailId, setUnlockedHtmlByMailId] = useState<
    Record<string, string>
  >({});
  const [unlockingMailIds, setUnlockingMailIds] = useState<
    Record<string, boolean>
  >({});
  const [expandedReplyPeers, setExpandedReplyPeers] = useState<
    Record<string, boolean>
  >({});
  const htmlCache = useChatBubbleHtmlCache(
    profileId,
    blockRemoteImages,
    mailStore.mails,
    activeMailIds,
  );

  if (prevProfileId !== profileId) {
    setPrevProfileId(profileId);
    setHtmlModeOverride({});
    setUnlockedHtmlByMailId({});
    setUnlockingMailIds({});
  }

  const ensureBubbleHtml = useCallback(
    (bubble: ChatBubble) =>
      htmlCache.ensureBubbleHtml(bubble, unlockedHtmlByMailId[bubble.id]),
    [htmlCache, unlockedHtmlByMailId],
  );

  const toggleBubbleHtmlMode = useCallback(
    (bubble: ChatBubble) => {
      const current = htmlModeOverride[bubble.id]
        ? htmlModeOverride[bubble.id] === "html"
        : Boolean(bubble.preferRichHtml);
      const nextMode: "html" | "plain" = current ? "plain" : "html";
      setHtmlModeOverride((prev) =>
        setBoundedRecord(
          prev,
          bubble.id,
          nextMode,
          MAX_CHAT_HTML_CACHE,
          activeMailIds,
        ),
      );
      if (nextMode === "html" && !bubble.bodyHtml) {
        void ensureBubbleHtml(bubble);
      }
    },
    [activeMailIds, ensureBubbleHtml, htmlModeOverride],
  );

  const allowBubbleRemoteImages = useCallback(
    async (bubble: ChatBubble) => {
      if (!bubble.id) return;
      setUnlockingMailIds((p) => ({ ...p, [bubble.id]: true }));
      try {
        let restored = "";
        if (isWailsDesktop()) {
          restored = await mailApi.allowRemoteImages(bubble.id);
        } else {
          const sourceHtml =
            bubble.bodyHtml || htmlCache.lazyHtmlByMailId[bubble.id] || "";
          restored = sourceHtml.replace(
            /\bdata-omnimail-blocked-src=/gi,
            "src=",
          );
          mailStore.updateMail?.(bubble.id, { remoteImagesAllowed: true });
        }
        if (restored) {
          setUnlockedHtmlByMailId((p) =>
            setBoundedRecord(
              p,
              bubble.id,
              restored,
              MAX_CHAT_HTML_CACHE,
              activeMailIds,
            ),
          );
          setHtmlModeOverride((p) =>
            setBoundedRecord(
              p,
              bubble.id,
              "html",
              MAX_CHAT_HTML_CACHE,
              activeMailIds,
            ),
          );
        }
      } catch (err) {
        toastStore.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      } finally {
        setUnlockingMailIds((p) => ({ ...p, [bubble.id]: false }));
      }
    },
    [activeMailIds, htmlCache.lazyHtmlByMailId, mailStore, toastStore],
  );

  const switchPeerCategory = useCallback(
    async (peerKey: string, target: "direct" | "automated") => {
      if (!peerKey) return;
      await chatApi.setPeerCategory(peerKey, target);
      if (target === "automated") {
        if (activeTab === "direct" || activeTab === "people") {
          setSelectedPeerKey("");
        }
        toastStore.pushToast({
          tone: "success",
          title: t("chat.movedToAutomatedToast"),
        });
      } else {
        if (activeTab === "automated") setActiveTab("all");
        setSelectedPeerKey(peerKey);
        toastStore.pushToast({
          tone: "success",
          title: t("chat.movedToDirectToast"),
        });
      }
      await reloadAllChat();
    },
    [activeTab, reloadAllChat, setActiveTab, setSelectedPeerKey, toastStore],
  );

  const expandAutomatedComposer = useCallback((peerKey: string) => {
    if (!peerKey) return;
    setExpandedReplyPeers((p) => ({ ...p, [peerKey]: true }));
  }, []);

  return {
    htmlCacheScopeKey: htmlCache.htmlCacheScopeKey,
    htmlModeOverride,
    toggleBubbleHtmlMode,
    lazyHtmlByMailId: htmlCache.lazyHtmlByMailId,
    lazyRemoteFlagsByMailId: htmlCache.lazyRemoteFlagsByMailId,
    loadingHtmlMailIds: htmlCache.loadingHtmlMailIds,
    ensureBubbleHtml,
    unlockedHtmlByMailId,
    unlockingMailIds,
    allowBubbleRemoteImages,
    expandedReplyPeers,
    expandAutomatedComposer,
    switchPeerCategory,
  };
}
