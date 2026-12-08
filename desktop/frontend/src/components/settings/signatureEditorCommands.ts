import type { RefObject } from "react";
import {
  applyComposeFormat,
  insertSafeLinkAtRange,
  restoreSelectionRange,
  type ComposeFormatCommand,
} from "../compose/composeEditorCommands";
import {
  escapeHtmlAttr,
  sanitizeSignatureHtml,
} from "../compose/composeRichHtml";

export function execSignatureFormat(
  el: HTMLDivElement,
  cmd: ComposeFormatCommand,
): void {
  applyComposeFormat(el, cmd);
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
  insertSafeLinkAtRange(el, savedRangeRef.current, url, text);
  savedRangeRef.current = null;
}

export function execSignatureImageUrl(
  el: HTMLDivElement,
  savedRangeRef: RefObject<Range | null>,
  url: string,
): void {
  restoreSelectionRange(el, savedRangeRef.current);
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
