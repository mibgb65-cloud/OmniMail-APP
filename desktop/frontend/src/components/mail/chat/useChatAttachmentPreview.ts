import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { mailApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { AttachmentItem } from "../../../types/mail";
import { mergeMailLightboxGallery } from "../reader/mailImageGallery";
import { cancelImagePeek } from "../reader/imagePeek";

export function useChatAttachmentPreview(
  attachments: AttachmentItem[],
  mailSubject = "",
) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const [pending, setPending] = useState("");
  const request = useRef(0);
  useEffect(
    () => () => {
      request.current++;
    },
    [workspace.activeProfileId],
  );
  async function preview(att: AttachmentItem) {
    cancelImagePeek();
    if (pending === att.id) return;
    const id = ++request.current;
    setPending("");
    if (att.status === "oversized") {
      workspace.setOverlay({ type: "attachment-transfer", mode: "oversized" });
      return;
    }
    if (att.kind !== "image") {
      workspace.setOverlay({
        type: "attachment-preview",
        profileId: workspace.activeProfileId,
        attachment: att,
        attachments,
        mailSubject,
      });
      return;
    }
    try {
      let ready = att;
      if (att.status !== "ready") {
        setPending(att.id);
        ready = await mailApi.downloadAttachment(att.id);
      }
      if (id !== request.current) return;
      const images = mergeMailLightboxGallery(
        [],
        attachments.map((item) => (item.id === att.id ? ready : item)),
        {
          attachment: t("imageLightbox.sourceAttachment"),
          body: t("imageLightbox.sourceInlineBody"),
        },
      );
      const initialIndex = images.findIndex(
        (item) => item.attachmentId === ready.id,
      );
      if (initialIndex === -1)
        throw new Error(t("imageLightbox.loadFailedTitle"));
      workspace.setOverlay({ type: "image-lightbox", images, initialIndex });
    } catch (error) {
      if (id === request.current)
        toastStore?.pushToast({
          tone: "danger",
          title: t("toasts.fetchAttFailed"),
          detail: parseBackendError(error).message,
        });
    } finally {
      if (id === request.current) setPending("");
    }
  }
  return { preview, pending };
}
