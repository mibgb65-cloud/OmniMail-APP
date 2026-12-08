import type {
  ComposeActiveFormats,
  ComposeFormatCommand,
  ComposeHeadingLevel,
  ComposeTextAlign,
} from "../editor/composeEditorTypes";

export type FormatGlyphName =
  | "undo"
  | "redo"
  | "bold"
  | "italic"
  | "underline"
  | "strike"
  | "textColor"
  | "highlight"
  | "alignLeft"
  | "alignCenter"
  | "alignRight"
  | "alignJustify"
  | "ul"
  | "ol"
  | "quote"
  | "code"
  | "codeBlock"
  | "hr"
  | "clear"
  | "link"
  | "chevronDown";

export interface FormatBtnDef {
  cmd: ComposeFormatCommand;
  glyph: FormatGlyphName;
  labelKey:
    | "compose.fmtUndo"
    | "compose.fmtRedo"
    | "compose.fmtBold"
    | "compose.fmtItalic"
    | "compose.fmtUnderline"
    | "compose.fmtStrike"
    | "compose.fmtUl"
    | "compose.fmtOl"
    | "compose.fmtQuote"
    | "compose.fmtCode"
    | "compose.fmtCodeBlock"
    | "compose.fmtHr"
    | "compose.fmtClear";
  shortcut?: string;
  activeKey?: keyof ComposeActiveFormats;
}

export const BASIC_FORMAT_BUTTONS: FormatBtnDef[] = [
  {
    cmd: "bold",
    glyph: "bold",
    labelKey: "compose.fmtBold",
    shortcut: "Ctrl+B",
    activeKey: "bold",
  },
  {
    cmd: "italic",
    glyph: "italic",
    labelKey: "compose.fmtItalic",
    shortcut: "Ctrl+I",
    activeKey: "italic",
  },
  {
    cmd: "underline",
    glyph: "underline",
    labelKey: "compose.fmtUnderline",
    shortcut: "Ctrl+U",
    activeKey: "underline",
  },
  {
    cmd: "strikeThrough",
    glyph: "strike",
    labelKey: "compose.fmtStrike",
    activeKey: "strikeThrough",
  },
];

export const LIST_BLOCK_BUTTONS: FormatBtnDef[] = [
  {
    cmd: "insertUnorderedList",
    glyph: "ul",
    labelKey: "compose.fmtUl",
    activeKey: "insertUnorderedList",
  },
  {
    cmd: "insertOrderedList",
    glyph: "ol",
    labelKey: "compose.fmtOl",
    activeKey: "insertOrderedList",
  },
  {
    cmd: "blockquote",
    glyph: "quote",
    labelKey: "compose.fmtQuote",
    activeKey: "blockquote",
  },
  {
    cmd: "code",
    glyph: "code",
    labelKey: "compose.fmtCode",
    activeKey: "code",
  },
  {
    cmd: "codeBlock",
    glyph: "codeBlock",
    labelKey: "compose.fmtCodeBlock",
    activeKey: "codeBlock",
  },
  {
    cmd: "horizontalRule",
    glyph: "hr",
    labelKey: "compose.fmtHr",
  },
  { cmd: "removeFormat", glyph: "clear", labelKey: "compose.fmtClear" },
];

export const HEADING_OPTIONS: Array<{
  level: ComposeHeadingLevel;
  labelKey:
    | "compose.headingParagraph"
    | "compose.headingH1"
    | "compose.headingH2"
    | "compose.headingH3";
}> = [
  { level: 0, labelKey: "compose.headingParagraph" },
  { level: 1, labelKey: "compose.headingH1" },
  { level: 2, labelKey: "compose.headingH2" },
  { level: 3, labelKey: "compose.headingH3" },
];

export const FONT_SIZE_OPTIONS: Array<{ label: string; value: string | null }> =
  [
    { label: "12px", value: "12px" },
    { label: "14px", value: "14px" },
    { label: "16px", value: "16px" },
    { label: "18px", value: "18px" },
    { label: "22px", value: "22px" },
  ];

export const ALIGN_OPTIONS: Array<{
  align: ComposeTextAlign;
  glyph: FormatGlyphName;
  labelKey:
    | "compose.alignLeft"
    | "compose.alignCenter"
    | "compose.alignRight"
    | "compose.alignJustify";
}> = [
  { align: "left", glyph: "alignLeft", labelKey: "compose.alignLeft" },
  { align: "center", glyph: "alignCenter", labelKey: "compose.alignCenter" },
  { align: "right", glyph: "alignRight", labelKey: "compose.alignRight" },
  { align: "justify", glyph: "alignJustify", labelKey: "compose.alignJustify" },
];

export const TEXT_COLOR_SWATCHES = [
  "#111827",
  "#4b5563",
  "#dc2626",
  "#ea580c",
  "#ca8a04",
  "#16a34a",
  "#2563eb",
  "#7c3aed",
  "#db2777",
  "#0891b2",
];

export const HIGHLIGHT_COLOR_SWATCHES = [
  "#fef08a",
  "#fed7aa",
  "#fecaca",
  "#bbf7d0",
  "#bfdbfe",
  "#e9d5ff",
  "#fbcfe8",
  "#e2e8f0",
];
