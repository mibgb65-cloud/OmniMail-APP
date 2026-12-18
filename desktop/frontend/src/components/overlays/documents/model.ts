import type { PDFDocumentProxy } from "pdfjs-dist";
import type { AttachmentItem } from "../../../types/mail";

export interface PreviewBlock {
  type: "paragraph" | "heading" | "subheading" | "list" | "image" | "table";
  text?: string;
  rows?: string[][];
  image?: string;
}
export interface PreviewPage {
  name?: string;
  text?: string;
  blocks?: PreviewBlock[];
  rows?: string[][];
}
export interface Preview {
  kind:
    | "sheet"
    | "slides"
    | "document"
    | "text"
    | "markdown"
    | "archive"
    | "pdf"
    | "summary";
  pages: PreviewPage[];
  truncated?: boolean;
  pdf?: PDFDocumentProxy;
}
export type Problem =
  | "invalid"
  | "unsupported"
  | "limit"
  | "locked"
  | "downloadFailed"
  | "loadFailed";
export type PreviewState =
  | { status: "loading" | "downloading" }
  | { status: "failed"; problem: Problem }
  | { status: "ready"; content: Preview };

export function fileExtension(file: AttachmentItem) {
  const suffix = file.name.match(/\.([a-z0-9]{1,10})$/i)?.[1];
  return (suffix || file.ext.replace(/^\./, "") || file.kind).toUpperCase();
}

export function fileTone(file: AttachmentItem) {
  const ext = fileExtension(file);
  if (/^(XLSX?|XLSM|CSV|TSV|ODS)$/.test(ext)) return "sheet";
  if (/^(PPTX?|PPTM|ODP)$/.test(ext)) return "slides";
  if (ext === "PDF" || file.kind === "pdf") return "pdf";
  if (file.kind === "zip") return "archive";
  return "document";
}

export function columnName(index: number) {
  let label = "";
  for (let n = index + 1; n > 0; n = Math.floor((n - 1) / 26))
    label = String.fromCharCode(65 + ((n - 1) % 26)) + label;
  return label;
}

export function pageText(page: PreviewPage) {
  if (page.text) return page.text;
  if (page.rows) return page.rows.map((row) => row.join("\t")).join("\n");
  return (page.blocks ?? [])
    .map(
      (block) =>
        block.text ?? block.rows?.map((row) => row.join("\t")).join("\n"),
    )
    .join("\n");
}
