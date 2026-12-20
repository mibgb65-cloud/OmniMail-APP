import type { RefObject } from "react";

export type ComposeTextAlign = "left" | "center" | "right" | "justify";
export type ComposeHeadingLevel = 0 | 1 | 2 | 3;

export type ComposeFormatCommand =
  | "undo"
  | "redo"
  | "bold"
  | "italic"
  | "underline"
  | "strikeThrough"
  | "insertUnorderedList"
  | "insertOrderedList"
  | "blockquote"
  | "code"
  | "codeBlock"
  | "horizontalRule"
  | "removeFormat";

export interface ComposeActiveFormats {
  bold: boolean;
  italic: boolean;
  underline: boolean;
  strikeThrough: boolean;
  insertUnorderedList: boolean;
  insertOrderedList: boolean;
  blockquote: boolean;
  code: boolean;
  codeBlock: boolean;
  link: boolean;
  heading: ComposeHeadingLevel;
  textAlign: ComposeTextAlign;
  fontSize: string;
  color: string;
  backgroundColor: string;
  canUndo: boolean;
  canRedo: boolean;
}

export const EMPTY_ACTIVE_FORMATS: ComposeActiveFormats = {
  bold: false,
  italic: false,
  underline: false,
  strikeThrough: false,
  insertUnorderedList: false,
  insertOrderedList: false,
  blockquote: false,
  code: false,
  codeBlock: false,
  link: false,
  heading: 0,
  textAlign: "left",
  fontSize: "",
  color: "",
  backgroundColor: "",
  canUndo: false,
  canRedo: false,
};

export interface ComposeLinkDraft {
  href: string;
  text: string;
  editingExisting: boolean;
}

export interface ComposeRichEditorHandle {
  execFormat: (cmd: ComposeFormatCommand) => void;
  setHeading: (level: ComposeHeadingLevel) => void;
  setFontSize: (size: string | null) => void;
  setTextColor: (color: string | null) => void;
  setBackgroundColor: (color: string | null) => void;
  setTextAlign: (align: ComposeTextAlign) => void;
  insertLink: (url: string, displayText: string) => void;
  removeLink: () => void;
  insertInlineImage: (
    url: string,
    contentId: string,
    filename?: string,
  ) => void;
  saveSelection: () => void;
  getSelectedText: () => string;
  getActiveLink: () => ComposeLinkDraft;
}

export interface ComposeRichEditorProps {
  draftId: string;
  body: string;
  bodyHtml?: string;
  readOnly?: boolean;
  placeholder: string;
  ariaLabel: string;
  editorHandleRef: RefObject<ComposeRichEditorHandle | null>;
  onChange: (plainText: string, safeHtml: string) => void;
  onActiveFormatsChange: (formats: ComposeActiveFormats) => void;
  onRequestSend: () => void;
  onRequestLink: () => void;
  onPasteImageFile: (file: File) => void;
  onPasteAttachmentFiles?: (files: File[]) => void;
}
