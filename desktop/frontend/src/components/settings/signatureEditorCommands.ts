import type { RefObject } from "react";
import {
  escapeHtmlAttr,
  sanitizeSignatureHtml,
} from "../compose/composeRichHtml";

export type SignatureFormatCommand =
  "bold" | "italic" | "underline" | "strikeThrough" | "removeFormat";

export interface SignatureActiveFormats {
  bold: boolean;
  italic: boolean;
  underline: boolean;
  strikeThrough: boolean;
}

export const EMPTY_SIGNATURE_FORMATS: SignatureActiveFormats = {
  bold: false,
  italic: false,
  underline: false,
  strikeThrough: false,
};

export function cloneSignatureSelection(
  editor: HTMLElement | null,
): Range | null {
  if (!editor) return null;
  const sel = window.getSelection();
  if (!sel || sel.rangeCount === 0) return null;
  const range = sel.getRangeAt(0);
  if (!editor.contains(range.commonAncestorContainer)) return null;
  return range.cloneRange();
}

function restoreSignatureSelection(
  editor: HTMLElement,
  savedRange: Range | null,
): void {
  editor.focus();
  const sel = window.getSelection();
  if (!sel) return;
  if (savedRange && editor.contains(savedRange.commonAncestorContainer)) {
    sel.removeAllRanges();
    sel.addRange(savedRange);
    return;
  }
  if (sel.rangeCount === 0 || !editor.contains(sel.anchorNode)) {
    const end = document.createRange();
    end.selectNodeContents(editor);
    end.collapse(false);
    sel.removeAllRanges();
    sel.addRange(end);
  }
}

export function querySignatureActiveFormats(
  editor: HTMLElement | null,
): SignatureActiveFormats {
  if (!editor) return EMPTY_SIGNATURE_FORMATS;
  const query = (cmd: string) => {
    try {
      return document.queryCommandState(cmd);
    } catch {
      return false;
    }
  };
  return {
    bold: query("bold"),
    italic: query("italic"),
    underline: query("underline"),
    strikeThrough: query("strikeThrough"),
  };
}

export function execSignatureFormat(
  el: HTMLDivElement,
  cmd: SignatureFormatCommand,
): void {
  el.focus();
  if (cmd === "removeFormat") {
    document.execCommand("removeFormat", false);
    document.execCommand("formatBlock", false, "div");
    return;
  }
  document.execCommand(cmd, false);
}

export function execSignatureColor(el: HTMLDivElement, hex: string): void {
  el.focus();
  document.execCommand("styleWithCSS", false, "true");
  document.execCommand("foreColor", false, hex);
}

export function execSignatureFontSize(
  el: HTMLDivElement,
  size: "2" | "3" | "4",
): void {
  el.focus();
  document.execCommand("fontSize", false, size);
}

export function execSignatureLink(
  el: HTMLDivElement,
  savedRangeRef: RefObject<Range | null>,
  url: string,
  text: string,
): void {
  restoreSignatureSelection(el, savedRangeRef.current);
  const label = escapeHtmlAttr(text.trim() || url);
  const safeHref = escapeHtmlAttr(url);
  document.execCommand(
    "insertHTML",
    false,
    `<a href="${safeHref}" target="_blank" rel="noopener noreferrer">${label}</a>`,
  );
  savedRangeRef.current = null;
}

export function execSignatureImageUrl(
  el: HTMLDivElement,
  savedRangeRef: RefObject<Range | null>,
  url: string,
): void {
  restoreSignatureSelection(el, savedRangeRef.current);
  const html = `<img src="${escapeHtmlAttr(url)}" alt="logo" style="max-height: 72px; width: auto" />`;
  document.execCommand("insertHTML", false, html);
  savedRangeRef.current = null;
}

export function execSignaturePasteHtml(
  el: HTMLDivElement,
  rawHtml: string,
): boolean {
  const safe = sanitizeSignatureHtml(rawHtml);
  if (!safe) return false;
  el.focus();
  document.execCommand("insertHTML", false, safe);
  return true;
}
