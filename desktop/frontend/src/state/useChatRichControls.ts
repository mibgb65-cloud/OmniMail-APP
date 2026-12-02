import { useCallback, useState } from "react";
import { t } from "../i18n";
import { chatApi, mailApi, parseBackendError } from "../services/backendClient";
import type { ChatBubble, ChatTabId } from "../types/chat";
import { isWailsDesktop } from "./storageHelpers";
import type { useMailStore } from "./useMailStore";
import type { useToasts } from "./useToasts";

interface RichControlsParams {
  activeTab: ChatTabId;
  setActiveTab: (tab: ChatTabId) => void;
  setSelectedPeerKey: (key: string) => void;
  mailStore: ReturnType<typeof useMailStore>;
  toastStore: ReturnType<typeof useToasts>;
  reloadAllChat: () => Promise<void>;
}

export function useChatRichControls({
  activeTab,
  setActiveTab,
  setSelectedPeerKey,
  mailStore,
  toastStore,
  reloadAllChat,
}: RichControlsParams) {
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

  const toggleBubbleHtmlMode = useCallback((bubble: ChatBubble) => {
    setHtmlModeOverride((prev) => {
      const cur = prev[bubble.id]
        ? prev[bubble.id] === "html"
        : Boolean(bubble.preferRichHtml);
      return { ...prev, [bubble.id]: cur ? "plain" : "html" };
    });
  }, []);

  const allowBubbleRemoteImages = useCallback(
    async (bubble: ChatBubble) => {
      if (!bubble.id) return;
      setUnlockingMailIds((p) => ({ ...p, [bubble.id]: true }));
      try {
        let restored = "";
        if (isWailsDesktop()) {
          restored = await mailApi.allowRemoteImages(bubble.id);
        } else {
          restored = (bubble.bodyHtml ?? "").replace(
            /\bdata-omnimail-blocked-src=/gi,
            "src=",
          );
          mailStore.updateMail?.(bubble.id, { remoteImagesAllowed: true });
        }
        if (restored) {
          setUnlockedHtmlByMailId((p) => ({ ...p, [bubble.id]: restored }));
          setHtmlModeOverride((p) => ({ ...p, [bubble.id]: "html" }));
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
    [mailStore, toastStore],
  );

  const switchPeerCategory = useCallback(
    async (peerKey: string, target: "direct" | "automated") => {
      if (!peerKey) return;
      await chatApi.setPeerCategory(peerKey, target);
      if (target === "automated") {
        if (activeTab === "direct") setSelectedPeerKey("");
        toastStore.pushToast({
          tone: "success",
          title: t("chat.movedToAutomatedToast"),
        });
      } else {
        setActiveTab("direct");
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
    htmlModeOverride,
    toggleBubbleHtmlMode,
    unlockedHtmlByMailId,
    unlockingMailIds,
    allowBubbleRemoteImages,
    expandedReplyPeers,
    expandAutomatedComposer,
    switchPeerCategory,
  };
}
