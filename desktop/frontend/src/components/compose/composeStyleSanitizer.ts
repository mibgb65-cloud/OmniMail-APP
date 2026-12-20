// 写信富文本安全内联样式白名单清洗与邮件样式归一化（纯函数，无 DOM 依赖）。

const HEX_COLOR_RE = /^#(?:[0-9a-f]{3}|[0-9a-f]{6})$/i;
const RGB_COLOR_RE =
  /^rgba?\(\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)\s*,\s*(?:25[0-5]|2[0-4]\d|1?\d?\d)(?:\s*,\s*(?:0|1|0?\.\d+))?\s*\)$/i;
const SAFE_ALIGN = new Set(["left", "center", "right", "justify"]);
const FONT_SIZE_PX_RE = /^(\d{1,2}(?:\.\d+)?)\s*px$/i;
const FONT_FAMILY_RE = /^[a-zA-Z0-9\u4e00-\u9fa5\s,'"-]{1,120}$/;
const IMG_WIDTH_PX_RE = /^(\d{2,4})(?:\.\d+)?px$/i;
const IMG_WIDTH_PCT_RE = /^(\d{2,3})%$/;
const DANGEROUS_CSS_RE =
  /url\s*\(|expression\s*\(|javascript:|vbscript:|@import|behavior:/i;

const BLOCK_ALIGN_TAGS = new Set([
  "p",
  "div",
  "h1",
  "h2",
  "h3",
  "h4",
  "blockquote",
  "li",
  "th",
  "td",
]);

const TEXT_STYLE_TAGS = new Set([
  "span",
  "p",
  "div",
  "h1",
  "h2",
  "h3",
  "h4",
  "li",
  "blockquote",
  "mark",
  "a",
  "strong",
  "b",
  "em",
  "i",
  "u",
  "s",
  "th",
  "td",
]);

export function sanitizeCssColor(raw: string): string | null {
  const val = raw.trim();
  if (!val || DANGEROUS_CSS_RE.test(val)) return null;
  if (HEX_COLOR_RE.test(val)) return val.toLowerCase();
  if (RGB_COLOR_RE.test(val)) return val.replace(/\s+/g, " ");
  return null;
}

export function sanitizeFontSize(raw: string): string | null {
  const m = FONT_SIZE_PX_RE.exec(raw.trim());
  if (!m) return null;
  const px = Math.round(Number(m[1]));
  if (!Number.isFinite(px) || px < 10 || px > 40) return null;
  return `${px}px`;
}

export function sanitizeFontFamily(raw: string): string | null {
  const val = raw.trim();
  if (!val || DANGEROUS_CSS_RE.test(val) || !FONT_FAMILY_RE.test(val)) {
    return null;
  }
  return val;
}

export function sanitizeImageWidth(raw: string): string | null {
  const val = raw.trim();
  if (!val) return null;
  const pct = IMG_WIDTH_PCT_RE.exec(val);
  if (pct) {
    const num = Number(pct[1]);
    return num >= 15 && num <= 100 ? `${num}%` : null;
  }
  const px = IMG_WIDTH_PX_RE.exec(val);
  if (px) {
    const num = Number(px[1]);
    return num >= 40 && num <= 1200 ? `${num}px` : null;
  }
  if (/^\d{2,4}$/.test(val)) {
    const num = Number(val);
    return num >= 40 && num <= 1200 ? `${num}px` : null;
  }
  return null;
}

export function sanitizeTextAlign(raw: string): string | null {
  const val = raw.trim().toLowerCase();
  return SAFE_ALIGN.has(val) ? val : null;
}

/**
 * 清洗元素内联 style，仅放行邮件正文排版必需的安全声明，屏蔽破坏布局与外链风险。
 */
export function sanitizeComposeInlineStyle(
  tag: string,
  rawStyle: string | undefined,
): string {
  if (!rawStyle || !rawStyle.trim()) return "";

  const allowAlign = BLOCK_ALIGN_TAGS.has(tag);
  const allowText = TEXT_STYLE_TAGS.has(tag);
  const allowImg = tag === "img";
  if (!allowAlign && !allowText && !allowImg) return "";

  const decls: string[] = [];
  const seen = new Set<string>();

  for (const part of rawStyle.split(";")) {
    const idx = part.indexOf(":");
    if (idx <= 0) continue;
    const prop = part.slice(0, idx).trim().toLowerCase();
    const val = part.slice(idx + 1).trim();
    if (!val || seen.has(prop) || DANGEROUS_CSS_RE.test(val)) continue;

    let clean: string | null = null;
    if (prop === "text-align" && allowAlign) {
      clean = sanitizeTextAlign(val);
    } else if (prop === "color" && allowText) {
      clean = sanitizeCssColor(val);
    } else if (prop === "background-color" && allowText) {
      clean = sanitizeCssColor(val);
    } else if (prop === "font-size" && allowText) {
      clean = sanitizeFontSize(val);
    } else if (prop === "font-family" && allowText) {
      clean = sanitizeFontFamily(val);
    } else if (prop === "width" && allowImg) {
      clean = sanitizeImageWidth(val);
    } else if (
      allowImg &&
      ((prop === "max-width" && val === "100%") ||
        (prop === "height" && val === "auto"))
    ) {
      clean = val;
    }

    if (clean) {
      seen.add(prop);
      decls.push(`${prop}: ${clean}`);
    }
  }

  return decls.join("; ");
}
