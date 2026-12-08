// 写信与签名富文本 HTML 属性与内联样式白名单清洗辅助（纯函数，无 DOM 依赖）。
import {
  sanitizeComposeInlineStyle,
  sanitizeImageWidth,
} from "./composeStyleSanitizer.ts";

const ALLOWED_CSS_PROPS = new Set(
  "color background background-color font-family font-size font-weight font-style text-decoration text-align line-height letter-spacing margin margin-top margin-right margin-bottom margin-left padding padding-top padding-right padding-bottom padding-left border border-top border-right border-bottom border-left border-collapse border-spacing border-radius width max-width min-width height max-height vertical-align display white-space opacity".split(
    " ",
  ),
);

const ALLOWED_DISPLAY_VALUES = new Set(
  "block inline inline-block table table-cell".split(" "),
);
const DIM_TAGS = new Set(["table", "tr", "td", "th", "img", "hr"]);
const ALIGN_TAGS = new Set(["table", "tr", "td", "th", "p", "div"]);

const DANGER_CSS_RE =
  /(?:expression\s*\(|javascript\s*:|vbscript\s*:|behavior\s*:|-moz-binding\s*:|url\s*\([^)]*\)|@import)/i;
const SAFE_DATA_IMG_RE =
  /^data:image\/(png|jpeg|jpg|gif|webp);base64,[A-Za-z0-9+/=\s]+$/i;
const SAFE_DIM_RE = /^\d{1,4}(?:px|%)?$/i;
const SAFE_ALIGN_RE = /^(?:left|right|center|justify|top|middle|bottom)$/i;
const SAFE_COLOR_RE =
  /^(?:#[0-9a-f]{3,8}|[a-z]{3,20}|rgba?\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}(?:\s*,\s*(?:0|1|0?\.\d+))?\s*\))$/i;
const SAFE_ID_RE = /^[A-Za-z0-9._:-]{1,120}$/;
const MAX_SIGNATURE_DATA_IMG_LEN = 700_000;

export function escapeHtmlAttr(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");
}

export function sanitizeSafeInlineStyle(rawStyle: string): string {
  if (!rawStyle?.trim()) return "";
  const safe: string[] = [];
  for (const decl of rawStyle.split(";")) {
    const idx = decl.indexOf(":");
    if (idx <= 0) continue;
    const prop = decl.slice(0, idx).trim().toLowerCase();
    const val = decl.slice(idx + 1).trim();
    if (!ALLOWED_CSS_PROPS.has(prop) || !val || DANGER_CSS_RE.test(val))
      continue;
    if (prop === "display" && !ALLOWED_DISPLAY_VALUES.has(val.toLowerCase()))
      continue;
    safe.push(`${prop}: ${val}`);
  }
  return safe.join("; ");
}

export function isSafeImageSrc(
  rawSrc: string,
  allowRemoteImages: boolean,
): boolean {
  const trimmed = rawSrc.trim();
  if (!trimmed) return false;
  if (trimmed.startsWith("/omnimail-cid/") || trimmed.startsWith("blob:"))
    return true;
  if (!allowRemoteImages) return false;
  if (
    trimmed.length <= MAX_SIGNATURE_DATA_IMG_LEN &&
    SAFE_DATA_IMG_RE.test(trimmed)
  )
    return true;
  try {
    const { protocol } = new URL(trimmed);
    return protocol === "https:" || protocol === "http:";
  } catch {
    return false;
  }
}

function pushMatched(
  parts: string[],
  attrs: Record<string, string>,
  name: string,
  re: RegExp,
  lower = false,
): void {
  const v = attrs[name]?.trim() ?? "";
  if (re.test(v)) {
    parts.push(`${name}="${escapeHtmlAttr(lower ? v.toLowerCase() : v)}"`);
  }
}

function appendCommonLayoutAttrs(
  tag: string,
  attrs: Record<string, string>,
  parts: string[],
  stripSignatureMarker: boolean,
): void {
  const cleanStyle = sanitizeSafeInlineStyle(attrs.style ?? "");
  if (cleanStyle) parts.push(`style="${escapeHtmlAttr(cleanStyle)}"`);
  if (
    !stripSignatureMarker &&
    tag === "div" &&
    attrs["data-omnimail-signature"] === "1"
  ) {
    parts.push('data-omnimail-signature="1"');
    pushMatched(parts, attrs, "data-account-id", SAFE_ID_RE);
  }
  if (DIM_TAGS.has(tag)) {
    pushMatched(parts, attrs, "width", SAFE_DIM_RE);
    pushMatched(parts, attrs, "height", SAFE_DIM_RE);
  }
  if (tag === "table") {
    for (const k of ["cellpadding", "cellspacing", "border"]) {
      pushMatched(parts, attrs, k, /^\d{1,3}$/);
    }
  }
  if (ALIGN_TAGS.has(tag)) {
    pushMatched(parts, attrs, "align", SAFE_ALIGN_RE, true);
    pushMatched(parts, attrs, "valign", SAFE_ALIGN_RE, true);
    pushMatched(parts, attrs, "bgcolor", SAFE_COLOR_RE);
  }
  if (tag === "td" || tag === "th") {
    pushMatched(parts, attrs, "colspan", /^\d{1,2}$/);
    pushMatched(parts, attrs, "rowspan", /^\d{1,2}$/);
  }
  if (tag === "font") {
    pushMatched(parts, attrs, "color", SAFE_COLOR_RE);
    pushMatched(parts, attrs, "size", /^[+-]?[1-7]$/);
    pushMatched(parts, attrs, "face", /^[A-Za-z0-9\s,'"-]{1,80}$/);
  }
}

function appendLinkOrImgAttrs(
  tag: string,
  attrs: Record<string, string>,
  parts: string[],
  allowRemoteImages: boolean,
  isSafeHref: (url: string) => boolean,
): boolean {
  if (tag === "a") {
    const href = attrs.href?.trim() ?? "";
    if (isSafeHref(href)) {
      parts.push(
        `href="${escapeHtmlAttr(href)}"`,
        'target="_blank"',
        'rel="noopener noreferrer"',
      );
    }
    return true;
  }
  if (tag === "img") {
    const src = attrs.src?.trim() ?? "";
    if (!isSafeImageSrc(src, allowRemoteImages)) return false;
    parts.push(`src="${escapeHtmlAttr(src)}"`);
    for (const k of ["data-cid", "alt"] as const) {
      if (attrs[k]?.trim())
        parts.push(`${k}="${escapeHtmlAttr(attrs[k].trim())}"`);
    }
  }
  return true;
}

export function formatSafeOpenTag(
  tag: string,
  attrs: Record<string, string>,
  opts: {
    allowRemoteImages: boolean;
    stripSignatureMarker: boolean;
    isSafeHref: (url: string) => boolean;
    bodyMode?: boolean;
  },
): string {
  if (tag === "br") return "<br />";
  if (opts.bodyMode && tag === "hr") return "<hr />";
  const parts: string[] = [];
  if (
    !appendLinkOrImgAttrs(
      tag,
      attrs,
      parts,
      opts.allowRemoteImages,
      opts.isSafeHref,
    )
  ) {
    return "";
  }
  if (opts.bodyMode) {
    if (tag === "img") {
      const w = sanitizeImageWidth(attrs.width ?? "");
      if (w) parts.push(`width="${escapeHtmlAttr(w)}"`);
    }
    const safeStyle = sanitizeComposeInlineStyle(tag, attrs.style);
    if (safeStyle) parts.push(`style="${escapeHtmlAttr(safeStyle)}"`);
  } else {
    appendCommonLayoutAttrs(tag, attrs, parts, opts.stripSignatureMarker);
  }
  if (tag === "hr" || tag === "img") {
    return parts.length ? `<${tag} ${parts.join(" ")} />` : `<${tag} />`;
  }
  return parts.length ? `<${tag} ${parts.join(" ")}>` : `<${tag}>`;
}
