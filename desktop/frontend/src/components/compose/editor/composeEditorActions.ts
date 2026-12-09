import type { Editor } from "@tiptap/react";
import type { RefObject } from "react";
import { escapeHtmlAttr } from "../composeRichHtml.ts";
import type {
  ComposeFormatCommand,
  ComposeHeadingLevel,
  ComposeLinkDraft,
  ComposeRichEditorHandle,
  ComposeTextAlign,
} from "./composeEditorTypes.ts";

export interface SavedEditorRange {
  from: number;
  to: number;
}

function restoreSavedSelection(
  editor: Editor,
  savedRef: RefObject<SavedEditorRange | null>,
): void {
  const saved = savedRef.current;
  if (!saved) return;
  const maxPos = editor.state.doc.content.size;
  const from = Math.max(0, Math.min(saved.from, maxPos));
  const to = Math.max(from, Math.min(saved.to, maxPos));
  editor.commands.setTextSelection({ from, to });
}

export function runComposeFormatCommand(
  editor: Editor,
  cmd: ComposeFormatCommand,
): void {
  const chain = editor.chain().focus();
  switch (cmd) {
    case "undo":
      chain.undo().run();
      return;
    case "redo":
      chain.redo().run();
      return;
    case "bold":
      chain.toggleBold().run();
      return;
    case "italic":
      chain.toggleItalic().run();
      return;
    case "underline":
      chain.toggleUnderline().run();
      return;
    case "strikeThrough":
      chain.toggleStrike().run();
      return;
    case "insertUnorderedList":
      chain.toggleBulletList().run();
      return;
    case "insertOrderedList":
      chain.toggleOrderedList().run();
      return;
    case "blockquote":
      chain.toggleBlockquote().run();
      return;
    case "code":
      chain.toggleCode().run();
      return;
    case "codeBlock":
      chain.toggleCodeBlock().run();
      return;
    case "horizontalRule":
      chain.setHorizontalRule().run();
      return;
    case "removeFormat":
      chain.unsetAllMarks().clearNodes().unsetTextAlign().run();
      return;
  }
}

function readLinkDraft(editor: Editor): ComposeLinkDraft {
  const { from, to, $from } = editor.state.selection;
  const selectedText = editor.state.doc.textBetween(from, to, " ").trim();
  const isLink = editor.isActive("link");
  const href = isLink
    ? String(editor.getAttributes("link").href ?? "").trim()
    : "";
  if (isLink && !selectedText) {
    let linkText = "";
    const parentOffset = $from.parentOffset;
    $from.parent.forEach((child, offset) => {
      const end = offset + child.nodeSize;
      if (parentOffset >= offset && parentOffset <= end && child.isText) {
        linkText = child.text ?? "";
      }
    });
    return { href, text: linkText.trim(), editingExisting: true };
  }
  return { href, text: selectedText, editingExisting: isLink };
}

export function buildTipTapEditorHandle(
  editorRef: RefObject<Editor | null>,
  savedSelRef: RefObject<SavedEditorRange | null>,
  readOnly: boolean,
): ComposeRichEditorHandle {
  const withEditor = (fn: (editor: Editor) => void) => {
    const ed = editorRef.current;
    if (!ed || ed.isDestroyed || readOnly) return;
    fn(ed);
  };

  return {
    execFormat: (cmd) => withEditor((ed) => runComposeFormatCommand(ed, cmd)),
    setHeading: (level: ComposeHeadingLevel) =>
      withEditor((ed) => {
        if (level === 0) ed.chain().focus().setParagraph().run();
        else ed.chain().focus().setHeading({ level }).run();
      }),
    setFontSize: (size) =>
      withEditor((ed) => {
        if (!size) ed.chain().focus().unsetFontSize().run();
        else ed.chain().focus().setFontSize(size).run();
      }),
    setTextColor: (color) =>
      withEditor((ed) => {
        if (!color) ed.chain().focus().unsetColor().run();
        else ed.chain().focus().setColor(color).run();
      }),
    setBackgroundColor: (color) =>
      withEditor((ed) => {
        if (!color) ed.chain().focus().unsetBackgroundColor().run();
        else ed.chain().focus().setBackgroundColor(color).run();
      }),
    setTextAlign: (align: ComposeTextAlign) =>
      withEditor((ed) => {
        ed.chain().focus().setTextAlign(align).run();
      }),
    insertLink: (url, displayText) =>
      withEditor((ed) => {
        restoreSavedSelection(ed, savedSelRef);
        const label = displayText.trim() || url;
        const safeHref = escapeHtmlAttr(url);
        const safeLabel = escapeHtmlAttr(label);
        const isEditing = ed.isActive("link");
        const chain = ed.chain().focus();
        if (isEditing) chain.extendMarkRange("link");
        chain
          .insertContent(
            `<a href="${safeHref}" target="_blank" rel="noopener noreferrer">${safeLabel}</a> `,
          )
          .run();
        savedSelRef.current = null;
      }),
    removeLink: () =>
      withEditor((ed) => {
        restoreSavedSelection(ed, savedSelRef);
        ed.chain().focus().extendMarkRange("link").unsetLink().run();
        savedSelRef.current = null;
      }),
    insertInlineImage: (url, contentId, filename = "") =>
      withEditor((ed) => {
        restoreSavedSelection(ed, savedSelRef);
        ed.chain()
          .focus()
          .insertContent([
            {
              type: "image",
              attrs: { src: url, "data-cid": contentId, alt: filename },
            },
            { type: "hardBreak" },
          ])
          .run();
        savedSelRef.current = null;
      }),
    saveSelection: () => {
      const ed = editorRef.current;
      if (!ed || ed.isDestroyed) return;
      const { from, to } = ed.state.selection;
      savedSelRef.current = { from, to };
    },
    getSelectedText: () => {
      const ed = editorRef.current;
      if (!ed || ed.isDestroyed) return "";
      const { from, to } = ed.state.selection;
      return ed.state.doc.textBetween(from, to, " ").trim();
    },
    getActiveLink: () => {
      const ed = editorRef.current;
      if (!ed || ed.isDestroyed) {
        return { href: "", text: "", editingExisting: false };
      }
      return readLinkDraft(ed);
    },
  };
}
