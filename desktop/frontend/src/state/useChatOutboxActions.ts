import { Events } from "@wailsio/runtime";
import { useCallback, useEffect } from "react";
import { t } from "../i18n";
import { composeApi, parseBackendError } from "../services/backendClient";
import type { ChatBubble } from "../types/chat";
import type { ComposeDraftState } from "../types/settings";
import { isWailsDesktop } from "./storageHelpers";
import type { useMailStore } from "./useMailStore";
import type { useToasts } from "./useToasts";

interface OutboxActionsDeps {
  enabled: boolean;
  selectedPeerKey: string;
  mailStore: ReturnType<typeof useMailStore>;
  toastStore: ReturnType<typeof useToasts>;
  reloadAllChat: () => Promise<void>;
  restoreToCapsule: (
    body: string,
    accountId: string,
    attachments: ComposeDraftState["attachments"],
  ) => void;
}

export function useChatOutboxActions({
  enabled,
  selectedPeerKey,
  mailStore,
  toastStore,
  reloadAllChat,
  restoreToCapsule,
}: OutboxActionsDeps) {
  const recallBubble = useCallback(
    async (bubble: ChatBubble) => {
      if (!selectedPeerKey) return;
      const key = bubble.outboxJobId || bubble.id;
      const fallbackBody = bubble.cleanParagraphs.join("\n");
      const fallbackAtts: ComposeDraftState["attachments"] =
        bubble.attachments.map((a) => ({
          id: a.id,
          name: a.name,
          sizeText: a.sizeText,
          sizeBytes: a.sizeBytes,
          status: "ready",
        }));

      if (!isWailsDesktop()) {
        mailStore.permanentDelete([bubble.id]);
        restoreToCapsule(fallbackBody, bubble.accountId, fallbackAtts);
        toastStore.pushToast({
          tone: "info",
          title: t("chat.recalledToComposerToast"),
        });
        await reloadAllChat();
        return;
      }

      try {
        if (bubble.outboxState === "undo_pending") {
          const restored = await composeApi.undoSend(key);
          if (restored?.id) await composeApi.deleteDraft(restored.id);
          restoreToCapsule(
            restored?.body || fallbackBody,
            restored?.accountId || bubble.accountId,
            restored?.attachments?.length ? restored.attachments : fallbackAtts,
          );
        } else {
          await composeApi.cancelOutboxJob(key);
          restoreToCapsule(fallbackBody, bubble.accountId, fallbackAtts);
        }
        toastStore.pushToast({
          tone: "info",
          title: t("chat.recalledToComposerToast"),
        });
        await reloadAllChat();
      } catch (err) {
        toastStore.pushToast({
          tone: "warning",
          title: t("toasts.undoFailedTitle"),
          detail: parseBackendError(err).message,
        });
      }
    },
    [mailStore, reloadAllChat, restoreToCapsule, selectedPeerKey, toastStore],
  );

  const retryBubble = useCallback(
    async (bubble: ChatBubble) => {
      const key = bubble.outboxJobId || bubble.id;
      if (!isWailsDesktop()) {
        mailStore.updateMail(bubble.id, {
          outboxError: undefined,
          statusBadge: undefined,
        });
        toastStore.pushToast({
          tone: "success",
          title: t("chat.retryQueuedToast"),
        });
        await reloadAllChat();
        return;
      }
      try {
        await composeApi.retryOutboxJob(key);
        toastStore.pushToast({
          tone: "success",
          title: t("chat.retryQueuedToast"),
        });
        await reloadAllChat();
      } catch (err) {
        toastStore.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        });
      }
    },
    [mailStore, reloadAllChat, toastStore],
  );

  const sendScheduledNow = useCallback(
    async (bubble: ChatBubble) => {
      const key = bubble.outboxJobId || bubble.id;
      if (!isWailsDesktop()) {
        mailStore.updateMail(bubble.id, {
          folder: "sent",
          scheduledAt: undefined,
          statusBadge: undefined,
        });
        toastStore.pushToast({
          tone: "success",
          title: t("chat.sentNowToast"),
        });
        await reloadAllChat();
        return;
      }
      try {
        await composeApi.sendNow(key);
        toastStore.pushToast({
          tone: "success",
          title: t("chat.sentNowToast"),
        });
        await reloadAllChat();
      } catch (err) {
        toastStore.pushToast({
          tone: "warning",
          title: parseBackendError(err).message,
        });
      }
    },
    [mailStore, reloadAllChat, toastStore],
  );

  useEffect(() => {
    if (!enabled || !isWailsDesktop()) return;
    let timer = 0;
    const off = Events.On("omnimail:outbox:updated", () => {
      window.clearTimeout(timer);
      timer = window.setTimeout(() => void reloadAllChat(), 120);
    });
    return () => {
      window.clearTimeout(timer);
      off();
    };
  }, [enabled, reloadAllChat]);

  return { recallBubble, retryBubble, sendScheduledNow };
}
