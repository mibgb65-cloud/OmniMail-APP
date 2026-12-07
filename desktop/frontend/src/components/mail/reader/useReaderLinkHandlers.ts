import { useCallback } from "react";
import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { openSafeExternalUrl } from "../../../state/desktopActions";
import { isWailsDesktop, parseMailtoUrl } from "../../../state/storageHelpers";
import type { AttachmentItem } from "../../../types/mail";
import type { LightboxImageItem } from "../../../types/ui";
import {
  canBypassExternalLinkConfirm,
  inspectExternalLink,
} from "./externalLinkGuard";
import {
  mergeMailLightboxGallery,
  normalizeImageKey,
} from "./mailImageGallery";

export function useReaderLinkHandlers(mailDanger: boolean) {
  const { workspace, composeStore, toastStore } = useApp();
  const { openPrefilledCompose, openNewCompose, updateDraft } = composeStore;
  const { activeProfileId, setOverlay } = workspace;
  const pushToast = toastStore?.pushToast;
  const { t } = useI18n();

  const onMailto = useCallback(
    (url: string) => {
      const p = parseMailtoUrl(url);
      if (!openPrefilledCompose) {
        openNewCompose(p.to, p.subject);
        if (p.body) updateDraft?.({ body: p.body });
        return;
      }
      void openPrefilledCompose(p).then((res) => {
        if (res.status === "opened" && res.replacedExisting) {
          pushToast?.({
            tone: "info",
            title: t("toasts.previousDraftSavedToFolder"),
          });
        } else if (res.status === "no-account") {
          pushToast?.({
            tone: "warning",
            title: t("toasts.mailtoRequiresAccountTitle"),
          });
          setOverlay({ type: "add-account" });
        } else if (res.status === "error" && res.message) {
          pushToast?.({ tone: "danger", title: res.message });
        }
      });
    },
    [
      openNewCompose,
      openPrefilledCompose,
      pushToast,
      setOverlay,
      t,
      updateDraft,
    ],
  );

  const onExternalLink = useCallback(
    ({ url, displayText }: { url: string; displayText: string }) => {
      const info = inspectExternalLink(url, { displayText, mailDanger });
      if (!info) return;
      if (canBypassExternalLinkConfirm(info, activeProfileId)) {
        void openSafeExternalUrl(info.fullUrl);
        return;
      }
      setOverlay({
        type: "external-link",
        url: info.fullUrl,
        displayText: info.displayText || undefined,
        mailDanger,
      });
    },
    [activeProfileId, mailDanger, setOverlay],
  );

  return { onMailto, onExternalLink };
}

export function useReaderImageHandlers(attachments: AttachmentItem[]) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const { setOverlay } = workspace;

  const onOpenImage = useCallback(
    (bodyImages: LightboxImageItem[], activeIndex: number) => {
      const clicked = bodyImages[activeIndex];
      const merged = mergeMailLightboxGallery(bodyImages, attachments, {
        body: t("imageLightbox.sourceInlineBody"),
        attachment: t("imageLightbox.sourceAttachment"),
      });
      const clickedKey = clicked
        ? normalizeImageKey(clicked.src, clicked.attachmentId)
        : "";
      const nextIdx = Math.max(
        0,
        merged.findIndex(
          (item) =>
            normalizeImageKey(item.src, item.attachmentId) === clickedKey,
        ),
      );
      setOverlay({
        type: "image-lightbox",
        images: merged,
        initialIndex: nextIdx,
      });
    },
    [attachments, setOverlay, t],
  );

  const onRetryInlineCid = useCallback(async (attId: string) => {
    if (isWailsDesktop()) {
      await mailApi.downloadAttachment(attId);
    }
  }, []);

  return { onOpenImage, onRetryInlineCid };
}
