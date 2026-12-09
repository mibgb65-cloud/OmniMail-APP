import { useEditor, type Editor } from "@tiptap/react";
import { useEffect, useMemo, useRef, type RefObject } from "react";
import {
  extractPlainTextFromHtml,
  plainTextToComposeHtml,
  sanitizeComposeHtml,
} from "../composeRichHtml";
import type { SavedEditorRange } from "./composeEditorActions";
import type { ComposeActiveFormats } from "./composeEditorTypes";
import {
  createComposeExtensions,
  extractClipboardImages,
  queryTipTapActiveFormats,
} from "./composeExtensions";

export interface UseComposeTipTapOptions {
  draftId: string;
  body: string;
  bodyHtml?: string;
  readOnly: boolean;
  ariaLabel: string;
  onChange: (plainText: string, safeHtml: string) => void;
  onActiveFormatsChange: (formats: ComposeActiveFormats) => void;
  onRequestSend: () => void;
  onRequestLink: () => void;
  onPasteImageFile: (file: File) => void;
  onDraftReset?: () => void;
}

export function resolveComposeIncomingHtml(
  body: string,
  bodyHtml?: string,
): string {
  return sanitizeComposeHtml(
    bodyHtml?.trim() ? bodyHtml : plainTextToComposeHtml(body),
  );
}

export function useComposeTipTap(options: UseComposeTipTapOptions): {
  editor: Editor | null;
  editorRef: RefObject<Editor | null>;
  savedSelRef: RefObject<SavedEditorRange | null>;
} {
  const {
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
    onDraftReset,
  } = options;

  const editorRef = useRef<Editor | null>(null);
  const savedSelRef = useRef<SavedEditorRange | null>(null);
  const lastEmittedRef = useRef<string>("");
  const lastDraftIdRef = useRef<string>(draftId);
  const cbRef = useRef(options);

  useEffect(() => {
    cbRef.current = {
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
      onDraftReset,
    };
  }, [
    ariaLabel,
    body,
    bodyHtml,
    draftId,
    onActiveFormatsChange,
    onChange,
    onDraftReset,
    onPasteImageFile,
    onRequestLink,
    onRequestSend,
    readOnly,
  ]);

  const extensions = useMemo(() => createComposeExtensions(), []);
  const initialContent = useMemo(
    () => resolveComposeIncomingHtml(body, bodyHtml),
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [],
  );

  const editor = useEditor({
    extensions,
    content: initialContent,
    editable: !readOnly,
    immediatelyRender: false,
    editorProps: {
      attributes: {
        class: "compose-editor compose-rich-editor",
        role: "textbox",
        "aria-multiline": "true",
        "aria-label": ariaLabel,
      },
      transformPastedHTML: (rawHtml) => sanitizeComposeHtml(rawHtml),
      handleKeyDown: (_view, event) => {
        const cb = cbRef.current;
        const mod = event.ctrlKey || event.metaKey;
        if (mod && event.key === "Enter") {
          event.preventDefault();
          if (!cb.readOnly) cb.onRequestSend();
          return true;
        }
        if (mod && event.key.toLowerCase() === "k") {
          event.preventDefault();
          if (!cb.readOnly) {
            const ed = editorRef.current;
            if (ed && !ed.isDestroyed) {
              const { from, to } = ed.state.selection;
              savedSelRef.current = { from, to };
            }
            cb.onRequestLink();
          }
          return true;
        }
        return false;
      },
      handlePaste: (_view, event) => {
        const cb = cbRef.current;
        if (cb.readOnly) return true;
        const imgFiles = extractClipboardImages(event.clipboardData);
        if (imgFiles.length > 0) {
          event.preventDefault();
          const ed = editorRef.current;
          if (ed && !ed.isDestroyed) {
            const { from, to } = ed.state.selection;
            savedSelRef.current = { from, to };
          }
          imgFiles.forEach(cb.onPasteImageFile);
          return true;
        }
        return false;
      },
    },
    onCreate: ({ editor: ed }) => {
      editorRef.current = ed;
      lastEmittedRef.current = sanitizeComposeHtml(ed.getHTML());
      cbRef.current.onActiveFormatsChange(queryTipTapActiveFormats(ed));
    },
    onUpdate: ({ editor: ed }) => {
      if (cbRef.current.readOnly) return;
      const safeHtml = sanitizeComposeHtml(ed.getHTML());
      lastEmittedRef.current = safeHtml;
      cbRef.current.onChange(extractPlainTextFromHtml(safeHtml), safeHtml);
      cbRef.current.onActiveFormatsChange(queryTipTapActiveFormats(ed));
    },
    onSelectionUpdate: ({ editor: ed }) => {
      cbRef.current.onActiveFormatsChange(queryTipTapActiveFormats(ed));
    },
    onBlur: ({ editor: ed }) => {
      const { from, to } = ed.state.selection;
      savedSelRef.current = { from, to };
    },
  });

  useEffect(() => {
    editorRef.current = editor;
  }, [editor]);

  useEffect(() => {
    if (!editor || editor.isDestroyed) return;
    editor.setEditable(!readOnly, false);
  }, [editor, readOnly]);

  useEffect(() => {
    if (!editor || editor.isDestroyed) return;
    const incoming = resolveComposeIncomingHtml(body, bodyHtml);
    if (
      lastDraftIdRef.current !== draftId ||
      incoming !== lastEmittedRef.current
    ) {
      lastDraftIdRef.current = draftId;
      lastEmittedRef.current = incoming;
      editor.commands.setContent(incoming, { emitUpdate: false });
      cbRef.current.onDraftReset?.();
      cbRef.current.onActiveFormatsChange(queryTipTapActiveFormats(editor));
    }
  }, [body, bodyHtml, draftId, editor]);

  return { editor, editorRef, savedSelRef };
}
