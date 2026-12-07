export interface MailtoPrefill {
  to: string[];
  cc?: string[];
  bcc?: string[];
  subject?: string;
  body?: string;
}

function safeDecodeMailtoComponent(raw: string): string {
  if (!raw) return "";
  // RFC 6068 §2：mailto 查询值采用百分号编码，字面量 "+" 不得转换成空格；孤立 "%" 容错还原。
  const safePercent = raw.replace(/%(?![0-9a-fA-F]{2})/g, "%25");
  try {
    return decodeURIComponent(safePercent);
  } catch {
    return raw;
  }
}

function splitMailtoAddressList(decoded: string): string[] {
  const out: string[] = [];
  let cur = "";
  let inQuotes = false;
  for (let i = 0; i < decoded.length; i += 1) {
    const ch = decoded[i];
    if (ch === '"' && decoded[i - 1] !== "\\") {
      inQuotes = !inQuotes;
      cur += ch;
      continue;
    }
    if (!inQuotes && (ch === "," || ch === ";")) {
      const trimmed = cur.replace(/[\r\n]+/g, " ").trim();
      if (trimmed) out.push(trimmed);
      cur = "";
      continue;
    }
    cur += ch;
  }
  const tail = cur.replace(/[\r\n]+/g, " ").trim();
  if (tail) out.push(tail);
  return out;
}

function appendUniqueAddresses(target: string[], incoming: string[]) {
  const seen = new Set(target.map((item) => item.toLowerCase()));
  for (const item of incoming) {
    const key = item.toLowerCase();
    if (!seen.has(key)) {
      seen.add(key);
      target.push(item);
    }
  }
}

export function parseMailtoUrl(rawUrl: string): MailtoPrefill {
  const trimmed = rawUrl.trim();
  if (!/^mailto:/i.test(trimmed)) return { to: [] };

  let rest = trimmed.slice("mailto:".length);
  const hashIdx = rest.indexOf("#");
  if (hashIdx >= 0) rest = rest.slice(0, hashIdx);

  const queryIdx = rest.indexOf("?");
  const addrPart = queryIdx >= 0 ? rest.slice(0, queryIdx) : rest;
  const queryPart = queryIdx >= 0 ? rest.slice(queryIdx + 1) : "";

  const to: string[] = [];
  const cc: string[] = [];
  const bcc: string[] = [];
  let subject: string | undefined;
  const bodySegments: string[] = [];

  if (addrPart) {
    appendUniqueAddresses(
      to,
      splitMailtoAddressList(safeDecodeMailtoComponent(addrPart)),
    );
  }

  if (queryPart) {
    for (const pair of queryPart.split("&")) {
      if (!pair) continue;
      const eqIdx = pair.indexOf("=");
      const rawKey = eqIdx >= 0 ? pair.slice(0, eqIdx) : pair;
      const rawVal = eqIdx >= 0 ? pair.slice(eqIdx + 1) : "";
      const key = safeDecodeMailtoComponent(rawKey).trim().toLowerCase();
      const val = safeDecodeMailtoComponent(rawVal);

      if (key === "to") {
        appendUniqueAddresses(to, splitMailtoAddressList(val));
      } else if (key === "cc") {
        appendUniqueAddresses(cc, splitMailtoAddressList(val));
      } else if (key === "bcc") {
        appendUniqueAddresses(bcc, splitMailtoAddressList(val));
      } else if (key === "subject") {
        const cleanSubject = val.replace(/[\r\n]+/g, " ");
        if (cleanSubject) subject = cleanSubject;
      } else if (key === "body") {
        const cleanBody = val.replace(/\r\n/g, "\n").replace(/\r/g, "\n");
        if (cleanBody) bodySegments.push(cleanBody);
      }
    }
  }

  return {
    to,
    ...(cc.length > 0 ? { cc } : {}),
    ...(bcc.length > 0 ? { bcc } : {}),
    ...(subject ? { subject } : {}),
    ...(bodySegments.length > 0 ? { body: bodySegments.join("\n") } : {}),
  };
}
