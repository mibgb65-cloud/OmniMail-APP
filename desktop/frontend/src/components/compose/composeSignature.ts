// 写信签名块构造、定位、账号切换自动替换与工具栏手动插删（纯函数，便于单测）。
import {
  escapeHtmlAttr,
  extractPlainTextFromHtml,
  plainTextToComposeHtml,
  sanitizeComposeHtml,
  sanitizeSignatureHtml,
} from "./composeRichHtml.ts";

export interface SignatureAccountLike {
  id?: string;
  signature?: string;
  signatureHtml?: string;
}

const SIG_OPEN_RE =
  /<div\b[^>]*\bdata-omnimail-signature\s*=\s*(?:"1"|'1'|1)[^>]*>/i;
const DIV_TAG_RE = /<\/?div\b[^>]*>/gi;

export function hasAccountSignature(
  account?: SignatureAccountLike | null,
): boolean {
  if (!account) return false;
  return Boolean(
    sanitizeSignatureHtml(account.signatureHtml ?? "").trim() ||
    (account.signature ?? "").trim(),
  );
}

export function buildComposeSignatureBlock(
  account?: SignatureAccountLike | null,
): string {
  if (!account) return "";
  const cleanHtml = sanitizeSignatureHtml(account.signatureHtml ?? "");
  const inner = cleanHtml || plainTextToComposeHtml(account.signature ?? "");
  if (!inner) return "";
  const accId = (account.id ?? "").trim();
  const idAttr = accId ? ` data-account-id="${escapeHtmlAttr(accId)}"` : "";
  return `<div data-omnimail-signature="1"${idAttr}><div>-- </div>${inner}</div>`;
}

export function findSignatureBlockSpan(
  html: string,
): { start: number; end: number } | null {
  if (!html) return null;
  const openMatch = SIG_OPEN_RE.exec(html);
  if (!openMatch) return null;

  const start = openMatch.index;
  DIV_TAG_RE.lastIndex = start;
  let depth = 0;
  let tagMatch: RegExpExecArray | null;
  while ((tagMatch = DIV_TAG_RE.exec(html)) !== null) {
    const raw = tagMatch[0];
    if (raw.startsWith("</")) {
      depth -= 1;
      if (depth === 0) {
        return { start, end: DIV_TAG_RE.lastIndex };
      }
    } else if (!raw.endsWith("/>")) {
      depth += 1;
    }
  }
  return { start, end: html.length };
}

export function hasComposeSignatureBlock(bodyHtml?: string): boolean {
  return Boolean(bodyHtml && SIG_OPEN_RE.test(bodyHtml));
}

function removeSignatureSpan(html: string): string {
  const span = findSignatureBlockSpan(html);
  if (!span) return html;
  let before = html.slice(0, span.start);
  const after = html.slice(span.end);
  before = before.replace(/(?:<div><br\s*\/?><\/div>){1,2}$/i, "");
  return `${before}${after}`.trim();
}

function appendSignatureBlock(baseHtml: string, sigBlock: string): string {
  const trimmed = baseHtml.trim();
  if (!trimmed) {
    return `<div><br /></div><div><br /></div>${sigBlock}`;
  }
  return `${trimmed}<div><br /></div>${sigBlock}`;
}

function normalizeDraftHtml(body: string, bodyHtml?: string): string {
  return bodyHtml?.trim()
    ? sanitizeComposeHtml(bodyHtml)
    : plainTextToComposeHtml(body);
}

/** 写信切换发件账号时，替换已有签名块或按新账号自动补齐/移除签名。 */
export function syncDraftSignatureForAccount(
  body: string,
  bodyHtml: string | undefined,
  nextAccount?: SignatureAccountLike | null,
): { body: string; bodyHtml: string; changed: boolean } {
  const currentHtml = normalizeDraftHtml(body, bodyHtml);
  const nextBlock = buildComposeSignatureBlock(nextAccount);
  const span = findSignatureBlockSpan(currentHtml);

  let nextHtml: string;
  if (span) {
    if (nextBlock) {
      nextHtml =
        currentHtml.slice(0, span.start) +
        nextBlock +
        currentHtml.slice(span.end);
    } else {
      nextHtml = removeSignatureSpan(currentHtml);
    }
  } else if (nextBlock) {
    nextHtml = appendSignatureBlock(currentHtml, nextBlock);
  } else {
    return { body, bodyHtml: currentHtml, changed: false };
  }

  return {
    body: extractPlainTextFromHtml(nextHtml),
    bodyHtml: nextHtml,
    changed: nextHtml !== currentHtml,
  };
}

/** 写信工具栏手动一键插入或移除当前账号签名。 */
export function toggleDraftSignature(
  body: string,
  bodyHtml: string | undefined,
  account?: SignatureAccountLike | null,
): {
  body: string;
  bodyHtml: string;
  action: "inserted" | "removed" | "empty";
} {
  const currentHtml = normalizeDraftHtml(body, bodyHtml);
  if (findSignatureBlockSpan(currentHtml)) {
    const nextHtml = removeSignatureSpan(currentHtml);
    return {
      body: extractPlainTextFromHtml(nextHtml),
      bodyHtml: nextHtml,
      action: "removed",
    };
  }
  const nextBlock = buildComposeSignatureBlock(account);
  if (!nextBlock) {
    return { body, bodyHtml: currentHtml, action: "empty" };
  }
  const nextHtml = appendSignatureBlock(currentHtml, nextBlock);
  return {
    body: extractPlainTextFromHtml(nextHtml),
    bodyHtml: nextHtml,
    action: "inserted",
  };
}
