import TextAlign from "@tiptap/extension-text-align";
import {
  BackgroundColor,
  Color,
  FontFamily,
  FontSize,
  TextStyle,
} from "@tiptap/extension-text-style";
import type { Editor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import { isSafeComposeHref } from "../composeRichHtml.ts";
import {
  EMPTY_ACTIVE_FORMATS,
  type ComposeActiveFormats,
  type ComposeHeadingLevel,
  type ComposeTextAlign,
} from "./composeEditorTypes.ts";
import { ComposeInlineImage } from "./composeInlineImageNode.ts";
import { ComposeSignatureNode } from "./composeSignatureNode.ts";

export function createComposeExtensions() {
  return [
    StarterKit.configure({
      heading: { levels: [1, 2, 3] },
      link: {
        openOnClick: false,
        autolink: true,
        linkOnPaste: true,
        HTMLAttributes: {
          target: "_blank",
          rel: "noopener noreferrer",
        },
        validate: (url: string) => isSafeComposeHref(url),
      },
    }),
    TextStyle,
    Color,
    BackgroundColor,
    FontSize,
    FontFamily,
    TextAlign.configure({
      types: ["heading", "paragraph"],
      alignments: ["left", "center", "right", "justify"],
      defaultAlignment: "left",
    }),
    ComposeInlineImage.configure({
      allowBase64: false,
    }),
    ComposeSignatureNode,
  ];
}

function readHeadingLevel(editor: Editor): ComposeHeadingLevel {
  if (editor.isActive("heading", { level: 1 })) return 1;
  if (editor.isActive("heading", { level: 2 })) return 2;
  if (editor.isActive("heading", { level: 3 })) return 3;
  return 0;
}

function readTextAlign(editor: Editor): ComposeTextAlign {
  if (editor.isActive({ textAlign: "center" })) return "center";
  if (editor.isActive({ textAlign: "right" })) return "right";
  if (editor.isActive({ textAlign: "justify" })) return "justify";
  return "left";
}

export function queryTipTapActiveFormats(
  editor: Editor | null,
): ComposeActiveFormats {
  if (!editor || editor.isDestroyed) return EMPTY_ACTIVE_FORMATS;
  const textStyle = editor.getAttributes("textStyle") as Record<
    string,
    unknown
  >;
  return {
    bold: editor.isActive("bold"),
    italic: editor.isActive("italic"),
    underline: editor.isActive("underline"),
    strikeThrough: editor.isActive("strike"),
    insertUnorderedList: editor.isActive("bulletList"),
    insertOrderedList: editor.isActive("orderedList"),
    blockquote: editor.isActive("blockquote"),
    code: editor.isActive("code"),
    codeBlock: editor.isActive("codeBlock"),
    link: editor.isActive("link"),
    heading: readHeadingLevel(editor),
    textAlign: readTextAlign(editor),
    fontSize: typeof textStyle.fontSize === "string" ? textStyle.fontSize : "",
    color: typeof textStyle.color === "string" ? textStyle.color : "",
    backgroundColor:
      typeof textStyle.backgroundColor === "string"
        ? textStyle.backgroundColor
        : "",
    canUndo: editor.can().undo(),
    canRedo: editor.can().redo(),
  };
}

export function extractClipboardFiles(data: DataTransfer | null | undefined): {
  images: File[];
  attachments: File[];
} {
  const fromItems = Array.from(data?.items ?? [])
    .filter((it) => it.kind === "file")
    .map((it) => it.getAsFile())
    .filter((f): f is File => Boolean(f));
  const files =
    fromItems.length > 0 ? fromItems : Array.from(data?.files ?? []);
  const images: File[] = [];
  const attachments: File[] = [];
  for (const file of files) {
    if (
      file.type.startsWith("image/") ||
      /\.(png|jpe?g|gif|webp|bmp|avif)$/i.test(file.name)
    ) {
      images.push(file);
    } else {
      attachments.push(file);
    }
  }
  return { images, attachments };
}

export function extractClipboardImages(
  data: DataTransfer | null | undefined,
): File[] {
  return extractClipboardFiles(data).images;
}
