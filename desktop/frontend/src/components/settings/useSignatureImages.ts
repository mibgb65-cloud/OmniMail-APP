import { useEffect, useRef, type ClipboardEvent, type RefObject } from "react";
import { useI18n } from "../../i18n";
import { composeMediaApi } from "../../services/composeMediaApi";
import { useApp } from "../../state/AppContext";
import { extractClipboardImages } from "../compose/editor/composeClipboard";
import {
  cloneSignatureSelection,
  execSignatureImages,
  execSignaturePasteHtml,
} from "./signatureEditorCommands";

export function useSignatureImages(
  editorKey: string,
  richRef: RefObject<HTMLDivElement | null>,
  savedRangeRef: RefObject<Range | null>,
  syncFromRichDom: () => void,
  onBusyChange: (busy: boolean) => void,
) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const profile = workspace.activeProfileId;
  const pending = useRef<AbortController | null>(null);

  useEffect(
    () => () => {
      if (!pending.current) return;
      pending.current.abort();
      pending.current = null;
      onBusyChange(false);
    },
    [editorKey, profile, onBusyChange],
  );

  function insert(urls: string[], range: Range | null) {
    if (!richRef.current) return;
    execSignatureImages(richRef.current, range, urls);
    savedRangeRef.current = null;
    syncFromRichDom();
  }

  async function insertFiles(files: File[], range: Range | null) {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    onBusyChange(true);
    try {
      const urls: string[] = [];
      for (const file of files) {
        const url = await composeMediaApi.saveSignatureImage(
          profile,
          file,
          controller.signal,
        );
        if (controller.signal.aborted) return;
        urls.push(url);
      }
      insert(urls, range);
    } catch (err) {
      if (!controller.signal.aborted) {
        const title = t("compose.inlineImageUploadFailed");
        toastStore.pushToast({
          tone: "danger",
          title,
          detail:
            err instanceof Error && err.message !== title
              ? err.message
              : undefined,
        });
      }
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        onBusyChange(false);
      }
    }
  }

  function onPaste(event: ClipboardEvent<HTMLDivElement>) {
    const editor = richRef.current;
    if (!editor) return;
    const images = extractClipboardImages(event.clipboardData);
    if (images.length) {
      event.preventDefault();
      void insertFiles(images, cloneSignatureSelection(editor));
      return;
    }
    const html = event.clipboardData.getData("text/html");
    if (!html.trim()) return;
    event.preventDefault();
    if (execSignaturePasteHtml(editor, html)) syncFromRichDom();
  }

  return {
    onPaste,
    onOpenImage: () => {
      savedRangeRef.current =
        cloneSignatureSelection(richRef.current) ?? savedRangeRef.current;
    },
    onImageFile: (file: File) =>
      void insertFiles([file], savedRangeRef.current),
    onInsertImageUrl: (url: string) => insert([url], savedRangeRef.current),
  };
}
