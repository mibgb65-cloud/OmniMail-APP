import type {
  ChatAvatarTone,
  ChatConversationKind,
  ChatMemberBadge,
} from "../types/chat";
import type { ContactItem } from "../types/workspace";

const TONES: ChatAvatarTone[] = [
  "blue",
  "indigo",
  "emerald",
  "amber",
  "slate",
  "rose",
];

const DEMO_PEER_OVERRIDES = new Map<string, "direct" | "automated">();

export function setDemoPeerCategoryOverride(
  peerKey: string,
  category: "direct" | "automated" | "auto",
): void {
  if (category === "auto") DEMO_PEER_OVERRIDES.delete(peerKey);
  else DEMO_PEER_OVERRIDES.set(peerKey, category);
}

export function getDemoPeerCategoryOverride(
  peerKey: string,
): "direct" | "automated" | undefined {
  return DEMO_PEER_OVERRIDES.get(peerKey);
}

export function resetDemoPeerCategoryOverrides(): void {
  DEMO_PEER_OVERRIDES.clear();
}

export function normalizeSubjectTopic(subject: string): string {
  let out = subject.trim();
  const re = /^(?:\s*(?:re|fwd|fw|回复|转发|答复)\s*[:：]\s*)+/i;
  while (re.test(out)) out = out.replace(re, "").trim();
  return out || "（无主题）";
}

export function cleanDemoLine(raw: string): string {
  let text = raw.trim();
  if (!text) return "";
  if (
    /<\s*(?:!doctype|html|head|body|style|table|div|p|br|span|img|a)\b/i.test(
      text,
    )
  ) {
    text = text
      .replace(/<style[\s\S]*?<\/style>/gi, " ")
      .replace(/<[^>]+>/g, " ")
      .trim();
  }
  const withoutAngle = text.replace(/<\s*https?:\/\/[^>\s]+\s*>/gi, "").trim();
  text = withoutAngle || text.replace(/<\s*(https?:\/\/[^>\s]+)\s*>/gi, "$1");
  return text.replace(/\s+/g, " ").trim();
}

export function stripDemoQuotes(paragraphs: string[]): {
  clean: string[];
  trimmed: number;
  hasTrimmed: boolean;
} {
  const clean: string[] = [];
  let trimmed = 0;
  let hitBoundary = false;
  for (const p of paragraphs) {
    const line = p.trim();
    if (!line) continue;
    if (
      hitBoundary ||
      /^on\s+.+wrote\s*[:：]$/i.test(line) ||
      /^(?:在.+写道|---+\s*原始邮件)/i.test(line) ||
      line === "--"
    ) {
      hitBoundary = true;
      trimmed += 1;
      continue;
    }
    if (line.startsWith(">")) {
      trimmed += 1;
      continue;
    }
    const cleaned = cleanDemoLine(line);
    if (cleaned && clean[clean.length - 1] !== cleaned) clean.push(cleaned);
  }
  if (clean.length === 0) {
    const fallback = paragraphs.map(cleanDemoLine).filter(Boolean);
    return { clean: fallback, trimmed: 0, hasTrimmed: false };
  }
  return { clean, trimmed, hasTrimmed: trimmed > 0 };
}

export function deriveDemoBadge(
  email: string,
  name: string,
  contacts: ContactItem[],
  selfEmails: Set<string>,
): ChatMemberBadge {
  const low = email.trim().toLowerCase();
  const matched = contacts.find(
    (c) =>
      c.email.toLowerCase() === low ||
      (c.alternateEmails ?? []).some((al) => al.toLowerCase() === low),
  );
  const display = matched?.name || name.trim() || low.split("@")[0] || "U";
  const avatarText = (display[0] ?? "U").toUpperCase();
  let hash = 0;
  for (let i = 0; i < low.length; i += 1) {
    hash = (hash * 31 + low.charCodeAt(i)) >>> 0;
  }
  return {
    name: display,
    email: low,
    avatarText: matched?.avatarText || avatarText,
    avatarTone: matched?.avatarTone ?? TONES[hash % TONES.length],
    isSelf: selfEmails.has(low),
  };
}

export function isAutomatedDemoSender(
  email: string,
  paragraphs: string[] = [],
  bodyHtml = "",
): boolean {
  const low = email.trim().toLowerCase();
  const [local = "", domain = ""] = low.split("@");
  if (
    /(?:^|[-_.+])(noreply|no-reply|donotreply|mailer-daemon|postmaster|bounces?|notifications?|notify|newsletters?|updates?|alerts?|digest|editorpicks|breakingnews|nytdirect|billing|invoices?|receipts?|renewals?|security|verify|verification|marketing|promotions?|promo|offers|deals|automated|system|robot)(?:$|[-_.+])/i.test(
      local,
    )
  ) {
    return true;
  }
  if (
    /^(?:e|em|mail|email|news|newsletter|notifications?|alerts?|updates?|promo|marketing)\./i.test(
      domain,
    )
  ) {
    return true;
  }
  const sample = `${paragraphs.join("\n").slice(-3000)}\n${bodyHtml.slice(-6000)}`;
  return /\b(?:unsubscribe|opt\s+out\s+of|manage\s+your\s+email\s+settings|manage\s+preferences|view\s+in\s+browser)\b|取消订阅|退订/i.test(
    sample,
  );
}

export function extractDemoEmailList(
  raw?: string,
): Array<{ name: string; email: string }> {
  if (!raw?.trim()) return [];
  return raw
    .split(/[,;，]/)
    .map((part) => {
      const s = part.trim();
      const angle = s.match(/^(.*?)\s*<([^>]+)>$/);
      if (angle) {
        return { name: angle[1].trim(), email: angle[2].trim().toLowerCase() };
      }
      return s.includes("@")
        ? { name: "", email: s.toLowerCase() }
        : { name: s, email: "" };
    })
    .filter((x) => x.email.includes("@"));
}

export function shouldPreferDemoRichHtml(
  isOut: boolean,
  convKind: ChatConversationKind,
  bodyHtml?: string,
  hasRemoteImages?: boolean,
  rawParas: string[] = [],
): boolean {
  if (isOut || !bodyHtml?.trim()) return false;
  if (
    convKind === "automated" ||
    hasRemoteImages ||
    /<\s*(?:img|table|svg|picture|video)\b|background-image\s*:/i.test(bodyHtml)
  ) {
    return true;
  }
  return (
    rawParas.filter((p) => /<\s*https?:\/\/[^>\s]+\s*>/i.test(p)).length >= 2
  );
}
