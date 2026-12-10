import { useCallback, useState } from "react";
import { t } from "../i18n";
import { composeApi, parseBackendError } from "../services/backendClient";
import {
  composeMediaApi,
  formatFileBytes,
  MAX_TOTAL_ATTACHMENTS_BYTES,
} from "../services/composeMediaApi";
import type { DesktopDroppedFileDTO } from "../services/fileDropEvents";
import type { ComposeDraftState } from "../types/settings";
import { isWailsDesktop } from "./storageHelpers";
import type { useToasts } from "./useToasts";

export interface CapsuleScheduleItem {
  text: string;
  unixMs: number;
}

export function useChatCapsuleMedia(
  selectedPeerKey: string,
  toastStore: ReturnType<typeof useToasts>,
) {
  const [attsByPeer, setAttsByPeer] = useState<
    Record<string, ComposeDraftState["attachments"]>
  >({});
  const [schedByPeer, setSchedByPeer] = useState<
    Record<string, CapsuleScheduleItem | null>
  >({});
  const [scheduleOpen, setScheduleOpen] = useState(false);

  const capsuleAttachments = attsByPeer[selectedPeerKey] ?? [];
  const capsuleSchedule = schedByPeer[selectedPeerKey] ?? null;

  const mergePeerAttachments = useCallback(
    (peerKey: string, incoming: ComposeDraftState["attachments"]) => {
      if (!peerKey || incoming.length === 0) return;
      setAttsByPeer((prev) => {
        const merged = [...(prev[peerKey] ?? []), ...incoming];
        const total = merged.reduce((sum, a) => sum + (a.sizeBytes ?? 0), 0);
        if (total > MAX_TOTAL_ATTACHMENTS_BYTES) {
          toastStore.pushToast({
            tone: "warning",
            title: t("toasts.attExceeds25MbTitle"),
            detail: t("toasts.attExceeds25MbDetail"),
          });
        }
        return { ...prev, [peerKey]: merged };
      });
    },
    [toastStore],
  );

  const pickCapsuleFiles = useCallback(async () => {
    if (!selectedPeerKey) return false;
    if (!isWailsDesktop()) return false;
    try {
      const picked = await composeApi.pickAttachments();
      mergePeerAttachments(selectedPeerKey, picked);
      return true;
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("toasts.readLocalAttFailed"),
        detail: parseBackendError(err).message,
      });
      return true;
    }
  }, [mergePeerAttachments, selectedPeerKey, toastStore]);

  const uploadCapsuleFiles = useCallback(
    async (rawFiles: FileList | File[], fromPaste = false) => {
      const list = Array.from(rawFiles).filter((f) => f && f.size >= 0);
      if (!selectedPeerKey || list.length === 0) return;
      const savedList: ComposeDraftState["attachments"] = [];
      for (const f of list) {
        try {
          const isGenericImage =
            fromPaste &&
            f.type.startsWith("image/") &&
            (!f.name || /^image\.(png|jpe?g|webp)$/i.test(f.name));
          const stamp = new Date().toTimeString().slice(0, 8).replace(/:/g, "");
          const namedFile = isGenericImage
            ? new File([f], `screenshot-${stamp}.png`, {
                type: f.type || "image/png",
              })
            : f;
          const saved = await composeMediaApi.saveDraftAttachmentFile(
            "chat-capsule",
            namedFile,
          );
          savedList.push({
            ...saved,
            sizeText: saved.sizeText || formatFileBytes(namedFile.size),
          });
          if (isGenericImage) {
            toastStore.pushToast({
              tone: "info",
              title: t("chat.pastedScreenshotToast", { name: namedFile.name }),
            });
          }
        } catch (err) {
          toastStore.pushToast({
            tone: "warning",
            title: t("toasts.readLocalAttFailed"),
            detail: parseBackendError(err).message,
          });
        }
      }
      mergePeerAttachments(selectedPeerKey, savedList);
    },
    [mergePeerAttachments, selectedPeerKey, toastStore],
  );

  const removeCapsuleAttachment = useCallback(
    (attId: string) => {
      if (!selectedPeerKey) return;
      setAttsByPeer((prev) => ({
        ...prev,
        [selectedPeerKey]: (prev[selectedPeerKey] ?? []).filter(
          (a) => a.id !== attId,
        ),
      }));
    },
    [selectedPeerKey],
  );

  const applyCapsuleSchedule = useCallback(
    (timeText: string) => {
      if (!selectedPeerKey) return false;
      const parsedMs = new Date(timeText.replace(" ", "T")).getTime();
      if (!Number.isFinite(parsedMs) || parsedMs <= Date.now()) {
        toastStore.pushToast({
          tone: "warning",
          title: t("toasts.pickFutureTime"),
        });
        return false;
      }
      setSchedByPeer((prev) => ({
        ...prev,
        [selectedPeerKey]: { text: timeText, unixMs: parsedMs },
      }));
      setScheduleOpen(false);
      return true;
    },
    [selectedPeerKey, toastStore],
  );

  const clearCapsuleSchedule = useCallback(() => {
    if (!selectedPeerKey) return;
    setSchedByPeer((prev) => ({ ...prev, [selectedPeerKey]: null }));
  }, [selectedPeerKey]);

  const clearPeerCapsuleExtras = useCallback((peerKey: string) => {
    setAttsByPeer((prev) => ({ ...prev, [peerKey]: [] }));
    setSchedByPeer((prev) => ({ ...prev, [peerKey]: null }));
    setScheduleOpen(false);
  }, []);

  const mergeNativeDroppedCapsuleFiles = useCallback(
    (files: DesktopDroppedFileDTO[]) => {
      if (!selectedPeerKey || files.length === 0) return;
      const now = Date.now();
      mergePeerAttachments(
        selectedPeerKey,
        files.map((f, i) => ({
          id: `att-${now}-${i}`,
          name: f.name,
          sizeBytes: f.sizeBytes,
          sizeText: f.sizeText || formatFileBytes(f.sizeBytes),
          filePath: f.path,
          mimeType: f.mimeType,
          status: "ready" as const,
        })),
      );
    },
    [mergePeerAttachments, selectedPeerKey],
  );

  return {
    capsuleAttachments,
    capsuleSchedule,
    scheduleOpen,
    setScheduleOpen,
    pickCapsuleFiles,
    uploadCapsuleFiles,
    removeCapsuleAttachment,
    applyCapsuleSchedule,
    clearCapsuleSchedule,
    clearPeerCapsuleExtras,
    mergePeerAttachments,
    mergeNativeDroppedCapsuleFiles,
  };
}
