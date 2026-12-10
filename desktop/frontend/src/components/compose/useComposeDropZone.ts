import { useCallback, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { isWailsDesktop } from "../../state/storageHelpers";
import { useNativeFileDropSurface } from "../../state/useNativeFileDropSurface";
import type { ComposeDraftState } from "../../types/settings";
import {
  applyNativeDroppedFilesToCompose,
  uploadComposeBrowserAttachmentFiles,
  uploadComposeInlineImageFile,
  type ComposeDropToast,
} from "./composeDropUpload";

interface UseComposeDropZoneArgs {
  draft: ComposeDraftState | null;
  aiBusy?: boolean;
  appendAttachments: (
    incoming: ComposeDraftState["attachments"],
    targetDraftId?: string,
  ) => number;
  pushToast: (toast: ComposeDropToast) => void;
  onInsertInlineImage: (
    url: string,
    contentId: string,
    filename: string,
  ) => void;
}

function hasFileTransfer(dt: DataTransfer | null): boolean {
  if (!dt) return false;
  return Array.from(dt.types ?? []).includes("Files");
}

export function useComposeDropZone({
  draft,
  aiBusy = false,
  appendAttachments,
  pushToast,
  onInsertInlineImage,
}: UseComposeDropZoneArgs) {
  const { t } = useI18n();
  const dragDepthRef = useRef(0);
  const [domDragging, setDomDragging] = useState(false);
  const [domShift, setDomShift] = useState(false);

  const { setDropTargetEl, nativeDragging, nativeShift, clearNativeDrag } =
    useNativeFileDropSurface("compose", (payload, shiftHeld) => {
      dragDepthRef.current = 0;
      setDomDragging(false);
      setDomShift(false);
      if (!draft || draft.minimized || aiBusy) return;
      applyNativeDroppedFilesToCompose(draft.id, payload.files, shiftHeld, {
        t,
        pushToast,
        appendAttachments,
        onInsertInlineImage,
      });
    });

  const dragging = (domDragging || nativeDragging) && !aiBusy;
  const shiftInline = domShift || nativeShift;

  const uploadInlineImageFile = useCallback(
    (file: File) => {
      if (!draft || aiBusy) return;
      uploadComposeInlineImageFile(draft.id, file, {
        t,
        pushToast,
        onInsertInlineImage,
      });
    },
    [aiBusy, draft, onInsertInlineImage, pushToast, t],
  );

  const uploadAttachmentFiles = useCallback(
    (files: File[]) => {
      if (!draft || aiBusy || files.length === 0) return;
      void uploadComposeBrowserAttachmentFiles(draft.id, files, {
        t,
        pushToast,
        appendAttachments,
        onInsertInlineImage,
      });
    },
    [aiBusy, appendAttachments, draft, onInsertInlineImage, pushToast, t],
  );

  const onDragEnter = useCallback((e: React.DragEvent) => {
    if (!hasFileTransfer(e.dataTransfer)) return;
    e.preventDefault();
    dragDepthRef.current += 1;
    setDomDragging(true);
    setDomShift(e.shiftKey);
  }, []);

  const onDragOver = useCallback((e: React.DragEvent) => {
    if (!hasFileTransfer(e.dataTransfer)) return;
    e.preventDefault();
    e.dataTransfer.dropEffect = "copy";
    setDomShift(e.shiftKey);
  }, []);

  const onDragLeave = useCallback((e: React.DragEvent) => {
    if (!hasFileTransfer(e.dataTransfer)) return;
    e.preventDefault();
    dragDepthRef.current = Math.max(0, dragDepthRef.current - 1);
    if (dragDepthRef.current === 0) {
      setDomDragging(false);
      setDomShift(false);
    }
  }, []);

  const onDrop = useCallback(
    (e: React.DragEvent) => {
      dragDepthRef.current = 0;
      setDomDragging(false);
      setDomShift(false);
      clearNativeDrag();
      if (!hasFileTransfer(e.dataTransfer)) return;
      e.preventDefault();
      if (!draft || aiBusy || isWailsDesktop()) return;

      const files = Array.from(e.dataTransfer.files ?? []);
      if (files.length === 0) return;
      const inlineTargets = e.shiftKey
        ? files.filter((f) => f.type.startsWith("image/"))
        : [];
      const attachmentTargets = e.shiftKey
        ? files.filter((f) => !f.type.startsWith("image/"))
        : files;
      inlineTargets.forEach(uploadInlineImageFile);
      uploadAttachmentFiles(attachmentTargets);
    },
    [
      aiBusy,
      clearNativeDrag,
      draft,
      uploadAttachmentFiles,
      uploadInlineImageFile,
    ],
  );

  return {
    dragging,
    shiftInline,
    uploadInlineImageFile,
    uploadAttachmentFiles,
    dropZoneProps: {
      ref: setDropTargetEl,
      "data-file-drop-target": "compose",
      onDragEnter,
      onDragOver,
      onDragLeave,
      onDrop,
    },
  };
}
