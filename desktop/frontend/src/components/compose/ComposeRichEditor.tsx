import { EditorContent } from "@tiptap/react";
import { useEffect, useImperativeHandle, useRef } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { buildTipTapEditorHandle } from "./editor/composeEditorActions";
import type {
  ComposeRichEditorHandle,
  ComposeRichEditorProps,
} from "./editor/composeEditorTypes";
import { ComposeImageToolbar } from "./editor/ComposeImageToolbar";
import { useComposeImageOverlay } from "./editor/useComposeImageOverlay";
import { useComposeTipTap } from "./editor/useComposeTipTap";

export type { ComposeRichEditorHandle };

export function ComposeRichEditor(props: ComposeRichEditorProps) {
  const { t } = useI18n();
  const {
    draftId,
    body,
    bodyHtml,
    readOnly = false,
    placeholder,
    ariaLabel,
    editorHandleRef,
    onChange,
    onActiveFormatsChange,
    onRequestSend,
    onRequestLink,
    onPasteImageFile,
    onPasteAttachmentFiles,
  } = props;

  const wrapRef = useRef<HTMLDivElement>(null);
  const clearOverlayRef = useRef<() => void>(() => undefined);

  const { editor, editorRef, savedSelRef } = useComposeTipTap({
    draftId,
    body,
    bodyHtml,
    readOnly,
    ariaLabel,
    onChange,
    onActiveFormatsChange,
    onRequestSend,
    onRequestLink,
    onPasteImageFile,
    onPasteAttachmentFiles,
    onDraftReset: () => clearOverlayRef.current(),
  });

  const {
    overlay,
    setImageWidth,
    applyToAll,
    removeSelectedImage,
    clearOverlay,
  } = useComposeImageOverlay(wrapRef, editor, readOnly);

  useEffect(() => {
    clearOverlayRef.current = clearOverlay;
  }, [clearOverlay]);

  useImperativeHandle(
    editorHandleRef,
    () => buildTipTapEditorHandle(editorRef, savedSelRef, readOnly),
    [editorRef, readOnly, savedSelRef],
  );

  const isEmpty = !body.trim() && !(bodyHtml ?? "").includes("<img");

  return (
    <div
      ref={wrapRef}
      className={`compose-rich-wrap${readOnly ? " is-readonly" : ""}`}
      data-empty={isEmpty ? "true" : "false"}
      data-placeholder={placeholder}
    >
      {readOnly && (
        <div className="compose-readonly-banner" role="status">
          <span className="compose-readonly-title">
            <Icon name="lock" size={12} />
            <span>{t("compose.editorReadonlyPill")}</span>
          </span>
        </div>
      )}
      <EditorContent editor={editor} className="compose-tiptap-host" />
      {!readOnly && overlay && (
        <ComposeImageToolbar
          overlay={overlay}
          onResize={setImageWidth}
          onApplyAll={applyToAll}
          onRemove={removeSelectedImage}
        />
      )}
    </div>
  );
}
