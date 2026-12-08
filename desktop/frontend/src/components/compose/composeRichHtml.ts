// 写信富文本 HTML 安全清洗、纯文本提取与安全链接校验（纯函数，无 DOM 依赖，便于单测）。
import {
  escapeHtmlAttr,
  formatSafeOpenTag,
  sanitizeSafeInlineStyle,
} from "./composeRichHtmlAttrs.ts";
import { sanitizeImageWidth } from "./composeStyleSanitizer.ts";

export { escapeHtmlAttr, sanitizeSafeInlineStyle };

const ALLOWED_TAGS = new Set(
  "p div br span b strong i em u s strike del mark sub sup ul ol li blockquote code pre a img h1 h2 h3 h4 hr table thead tbody tfoot tr th td font small center".split(
    " ",
  ),
);

const STRIP_CONTENT_RE =
  /<\s*(script|style|iframe|object|embed|svg|math|noscript|template|form)[^>]*>[\s\S]*?<\s*\/\s*\1\s*>/gi;
const SELF_CLOSE_DANGER_RE =
  /<\s*(script|style|iframe|object|embed|svg|math|link|meta|base|input|button|textarea|select)[^>]*\/?>/gi;
const COMMENT_RE = /<!--[\s\S]*?-->/g;
const TAG_RE = /<\/?([a-zA-Z][a-zA-Z0-9:-]*)(\s[^<>]*?)?\/?>/g;
const ATTR_RE =
  /([a-zA-Z_:][-a-zA-Z0-9_:.]*)\s*(?:=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>`]+)))?/g;

function unescapeBasicEntities(value: string): string {
  return value
    .replace(/&nbsp;/gi, " ")
    .replace(/&quot;/gi, '"')
    .replace(/&#39;|&apos;/gi, "'")
    .replace(/&lt;/gi, "<")
    .replace(/&gt;/gi, ">")
    .replace(/&amp;/gi, "&");
}

export function isSafeComposeHref(rawUrl: string): boolean {
  const trimmed = rawUrl.trim();
  if (!trimmed) return false;
  try {
    const parsed = new URL(trimmed);
    return (
      parsed.protocol === "http:" ||
      parsed.protocol === "https:" ||
      parsed.protocol === "mailto:"
    );
  } catch {
    return false;
  }
}

export function normalizeComposeHref(rawUrl: string): string | null {
  const trimmed = rawUrl.trim();
  if (!trimmed) return null;
  if (/^[a-zA-Z][a-zA-Z0-9+.-]*:/.test(trimmed)) {
    return isSafeComposeHref(trimmed) ? trimmed : null;
  }
  if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmed)) {
    return `mailto:${trimmed}`;
  }
  const withHttps = `https://${trimmed}`;
  return isSafeComposeHref(withHttps) ? withHttps : null;
}

function extractTagAttrs(rawAttrs: string): Record<string, string> {
  const out: Record<string, string> = {};
  if (!rawAttrs) return out;
  let m: RegExpExecArray | null;
  ATTR_RE.lastIndex = 0;
  while ((m = ATTR_RE.exec(rawAttrs)) !== null) {
    const name = m[1].toLowerCase();
    const val = m[2] ?? m[3] ?? m[4] ?? "";
    if (!name.startsWith("on")) {
      out[name] = unescapeBasicEntities(val);
    }
  }
  return out;
}

function sanitizeRichHtmlCore(
  rawHtml: string,
  opts: { allowRemoteImages: boolean; stripSignatureMarker: boolean },
): string {
  if (!rawHtml || !rawHtml.trim()) return "";
  const preCleaned = rawHtml
    .replace(COMMENT_RE, "")
    .replace(STRIP_CONTENT_RE, "")
    .replace(SELF_CLOSE_DANGER_RE, "");

  let sigDepth = 0;
  const cleaned = preCleaned.replace(
    TAG_RE,
    (full, rawTag: string, rawAttrs = "") => {
      const tag = rawTag.toLowerCase();
      const isClosing = full.startsWith("</");
      if (!ALLOWED_TAGS.has(tag)) return "";
      if (isClosing) {
        if (tag === "div" && sigDepth > 0) sigDepth -= 1;
        return tag === "br" || tag === "img" || tag === "hr" ? "" : `</${tag}>`;
      }
      const attrs = extractTagAttrs(rawAttrs);
      if (tag === "div") {
        if (
          !opts.stripSignatureMarker &&
          attrs["data-omnimail-signature"] === "1"
        ) {
          sigDepth += 1;
        } else if (sigDepth > 0) {
          sigDepth += 1;
        }
      }
      return formatSafeOpenTag(tag, attrs, {
        allowRemoteImages: opts.allowRemoteImages || sigDepth > 0,
        stripSignatureMarker: opts.stripSignatureMarker,
        isSafeHref: isSafeComposeHref,
        bodyMode: !opts.allowRemoteImages && sigDepth === 0,
      });
    },
  );
  return cleaned.trim();
}

export function sanitizeComposeHtml(rawHtml: string): string {
  return sanitizeRichHtmlCore(rawHtml, {
    allowRemoteImages: false,
    stripSignatureMarker: false,
  });
}

export function sanitizeSignatureHtml(rawHtml: string): string {
  return sanitizeRichHtmlCore(rawHtml, {
    allowRemoteImages: true,
    stripSignatureMarker: true,
  });
}

export function buildInlineImageHtml(
  url: string,
  contentId: string,
  alt = "",
  width = "",
): string {
  const parts = [
    `src="${escapeHtmlAttr(url)}"`,
    `data-cid="${escapeHtmlAttr(contentId)}"`,
  ];
  if (alt.trim()) parts.push(`alt="${escapeHtmlAttr(alt.trim())}"`);
  const safeW = sanitizeImageWidth(width);
  if (safeW) {
    parts.push(`width="${escapeHtmlAttr(safeW)}"`);
    parts.push(`style="width: ${escapeHtmlAttr(safeW)}"`);
  }
  return `<img ${parts.join(" ")} />`;
}

export function extractPlainTextFromHtml(rawHtml: string): string {
  if (!rawHtml || !rawHtml.trim()) return "";
  const prepared = rawHtml
    .replace(COMMENT_RE, "")
    .replace(STRIP_CONTENT_RE, "")
    .replace(/<\s*br\s*\/?>/gi, "\n")
    .replace(/<\s*li[^>]*>/gi, "• ")
    .replace(/<\s*\/\s*(p|div|li|blockquote|pre|h[1-6]|tr)\s*>/gi, "\n")
    .replace(/<\s*hr\s*\/?>/gi, "\n---\n")
    .replace(/<[^>]+>/g, "");

  return unescapeBasicEntities(prepared)
    .replace(/\r\n/g, "\n")
    .replace(/[ \t]+\n/g, "\n")
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

export function plainTextToComposeHtml(text: string): string {
  if (!text) return "";
  const normalized = text.replace(/\r\n/g, "\n");
  if (!normalized.trim()) return "";
  return normalized
    .split("\n")
    .map((line) =>
      line ? `<div>${escapeHtmlAttr(line)}</div>` : "<div><br /></div>",
    )
    .join("");
}
