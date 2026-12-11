export interface ParsedRecipient {
  name: string;
  email: string;
  raw: string;
}

const ANGLE_EMAIL_RE = /^(.*?)\s*<([^<>@\s]+@[^<>@\s]+)>\s*$/s;

function unquoteDisplayName(raw: string): string {
  let s = raw.trim();
  if (
    s.length >= 2 &&
    ((s.startsWith('"') && s.endsWith('"')) ||
      (s.startsWith("'") && s.endsWith("'")))
  ) {
    s = s.slice(1, -1).replace(/\\(["'\\])/g, "$1");
  }
  return s.replace(/^["'<]+|["'>]+$/g, "").trim();
}

function splitAddressString(raw: string): string[] {
  const trimmed = raw.trim();
  if (!trimmed) return [];

  if (!trimmed.includes("@")) {
    if (/[：:·]/.test(trimmed)) return [trimmed];
    return trimmed
      .split(/[,;，、\r\n]+/)
      .map((s) => s.trim())
      .filter(Boolean);
  }

  const rawSegments: string[] = [];
  let inQuote = false;
  let escaped = false;
  let angleDepth = 0;
  let start = 0;

  for (let i = 0; i < trimmed.length; i++) {
    const ch = trimmed[i];
    if (escaped) {
      escaped = false;
      continue;
    }
    if (ch === "\\" && inQuote) {
      escaped = true;
      continue;
    }
    if (ch === '"') {
      inQuote = !inQuote;
      continue;
    }
    if (!inQuote) {
      if (ch === "<") {
        angleDepth++;
        continue;
      }
      if (ch === ">" && angleDepth > 0) {
        angleDepth--;
        continue;
      }
      if (
        angleDepth === 0 &&
        (ch === "," || ch === ";" || ch === "\n" || ch === "\r")
      ) {
        const piece = trimmed.slice(start, i).trim();
        if (piece) rawSegments.push(piece);
        start = i + 1;
      }
    }
  }
  const tail = trimmed.slice(start).trim();
  if (tail) rawSegments.push(tail);

  // 容错合并历史未加引号但显示名内含逗号的片段（例如 `Doe, John <john@example.com>`）
  const merged: string[] = [];
  let pendingNameParts: string[] = [];
  for (const seg of rawSegments) {
    if (!seg.includes("@")) {
      pendingNameParts.push(seg);
      continue;
    }
    if (pendingNameParts.length > 0) {
      if (seg.includes("<") && seg.includes(">")) {
        merged.push(`${pendingNameParts.join(", ")}, ${seg}`);
      } else {
        merged.push(...pendingNameParts, seg);
      }
      pendingNameParts = [];
    } else {
      merged.push(seg);
    }
  }
  if (pendingNameParts.length > 0) {
    merged.push(...pendingNameParts);
  }
  return merged;
}

/** 拆分收件人字符串或数组为独立地址项，不丢失任何地址且保护带逗号的引号显示名 */
export function splitRecipientTokens(
  input: string | readonly string[] | undefined | null,
): string[] {
  if (!input) return [];
  if (Array.isArray(input)) {
    const out: string[] = [];
    for (const entry of input) {
      if (typeof entry === "string") {
        out.push(...splitAddressString(entry));
      }
    }
    return out;
  }
  if (typeof input === "string") {
    return splitAddressString(input);
  }
  return [];
}

export function parseRecipientToken(raw: string): ParsedRecipient {
  const trimmed = raw.trim();
  if (!trimmed) return { name: "", email: "", raw: "" };

  const match = ANGLE_EMAIL_RE.exec(trimmed);
  if (match) {
    const cleanEmail = match[2].trim();
    const cleanName = unquoteDisplayName(match[1]);
    if (cleanName && cleanName.toLowerCase() !== cleanEmail.toLowerCase()) {
      return { name: cleanName, email: cleanEmail, raw: trimmed };
    }
    return { name: "", email: cleanEmail, raw: trimmed };
  }

  const unquoted = unquoteDisplayName(trimmed);
  if (unquoted.includes("@") && !/\s/.test(unquoted)) {
    return { name: "", email: unquoted, raw: trimmed };
  }
  return { name: unquoted, email: "", raw: trimmed };
}

export function parseRecipientList(
  input: string | readonly string[] | undefined | null,
): ParsedRecipient[] {
  return splitRecipientTokens(input).map(parseRecipientToken);
}

export function formatRecipientSummaryText(
  input: string | readonly string[] | undefined | null,
): string {
  if (!input) return "";
  if (Array.isArray(input)) {
    return input
      .map((s) => s.trim())
      .filter(Boolean)
      .join(", ");
  }
  return typeof input === "string" ? input.trim() : "";
}
