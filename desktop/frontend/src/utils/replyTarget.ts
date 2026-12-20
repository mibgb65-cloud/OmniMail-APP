import type { MailItem } from "../types/mail.ts";
import { parseRecipientToken, splitRecipientTokens } from "./recipientList.ts";

export type ReplyTargetSource = "reply-to" | "from" | "none";

export interface ResolvedReplyTargets {
  recipients: string[];
  source: ReplyTargetSource;
}

export interface RecipientValidationResult {
  valid: string[];
  invalid: string[];
  allTokens: string[];
}

const FORBIDDEN_EMAIL_CHARS_RE = /[\s<>"',;]/;

function hasControlChar(s: string): boolean {
  for (let i = 0; i < s.length; i++) {
    const code = s.charCodeAt(i);
    if (code < 0x20 || code === 0x7f) return true;
  }
  return false;
}

/** 校验单个纯邮箱地址是否具备合法本地部分与点分域名 */
export function isValidEmailAddress(raw: string): boolean {
  const email = raw.trim().toLowerCase();
  if (!email || hasControlChar(email) || FORBIDDEN_EMAIL_CHARS_RE.test(email)) {
    return false;
  }
  const at = email.indexOf("@");
  if (at <= 0 || at !== email.lastIndexOf("@") || at >= email.length - 1) {
    return false;
  }
  const domain = email.slice(at + 1);
  if (
    !domain.includes(".") ||
    domain.startsWith(".") ||
    domain.endsWith(".") ||
    domain.includes("..")
  ) {
    return false;
  }
  return domain
    .split(".")
    .every(
      (label) =>
        label.length > 0 && !label.startsWith("-") && !label.endsWith("-"),
    );
}

/** 校验单条收件人项（纯邮箱或 `Name <email>`）是否包含有效邮箱地址 */
export function isValidRecipientToken(raw: string): boolean {
  const parsed = parseRecipientToken(raw);
  return isValidEmailAddress(parsed.email);
}

/** 将有效姓名与邮箱格式化为标准收件人展示/发信文本；邮箱无效返回空串 */
export function formatRecipientDisplay(name: string, email: string): string {
  const cleanEmail = email.trim().toLowerCase();
  if (!isValidEmailAddress(cleanEmail)) return "";
  const cleanName = name.trim();
  if (!cleanName || cleanName.toLowerCase() === cleanEmail) {
    return cleanEmail;
  }
  if (/[,;"<>]/.test(cleanName)) {
    const escaped = cleanName.replace(/\\/g, "\\\\").replace(/"/g, '\\"');
    return `"${escaped}" <${cleanEmail}>`;
  }
  return `${cleanName} <${cleanEmail}>`;
}

/** 拆分并校验收件人输入（字符串或数组），区分有效项与无效项并按邮箱去重 */
export function validateRecipientTokens(
  input: string | readonly string[] | undefined | null,
): RecipientValidationResult {
  const allTokens = splitRecipientTokens(input);
  const valid: string[] = [];
  const invalid: string[] = [];
  const seen = new Set<string>();

  for (const token of allTokens) {
    const parsed = parseRecipientToken(token);
    const email = parsed.email.trim().toLowerCase();
    if (!isValidEmailAddress(email)) {
      invalid.push(token);
      continue;
    }
    if (seen.has(email)) continue;
    seen.add(email);
    valid.push(formatRecipientDisplay(parsed.name, email));
  }

  return { valid, invalid, allTokens };
}

/** 从原始 RFC5322 邮件头块展开折行并提取指定字段值 */
export function extractRawHeaderField(
  rawHeaders: string | undefined,
  key: string,
): string[] {
  if (!rawHeaders) return [];
  const lines = rawHeaders.replace(/\r\n/g, "\n").split("\n");
  const unfolded: string[] = [];
  for (const line of lines) {
    if (line === "") break;
    if ((line.startsWith(" ") || line.startsWith("\t")) && unfolded.length) {
      unfolded[unfolded.length - 1] += ` ${line.trimStart()}`;
      continue;
    }
    unfolded.push(line);
  }
  const lowerKey = key.toLowerCase();
  const out: string[] = [];
  for (const entry of unfolded) {
    const colon = entry.indexOf(":");
    if (colon <= 0) continue;
    if (entry.slice(0, colon).trim().toLowerCase() === lowerKey) {
      const value = entry.slice(colon + 1).trim();
      if (value) out.push(value);
    }
  }
  return out;
}

/** 统一解析回复目标地址：优先有效 Reply-To，其次有效 From，避免无效地址进入发信链路 */
export function resolveReplyTargets(
  mail: Pick<MailItem, "senderName" | "senderEmail" | "replyTo" | "rawHeaders">,
): ResolvedReplyTargets {
  const fromReplyToDto = validateRecipientTokens(mail.replyTo).valid;
  if (fromReplyToDto.length > 0) {
    return { recipients: fromReplyToDto, source: "reply-to" };
  }

  const rawReplyTo = extractRawHeaderField(mail.rawHeaders, "Reply-To");
  const fromReplyToHeader = validateRecipientTokens(rawReplyTo).valid;
  if (fromReplyToHeader.length > 0) {
    return { recipients: fromReplyToHeader, source: "reply-to" };
  }

  const directSender = formatRecipientDisplay(
    mail.senderName ?? "",
    mail.senderEmail ?? "",
  );
  if (directSender) {
    return { recipients: [directSender], source: "from" };
  }

  const parsedSenderField = validateRecipientTokens(mail.senderEmail).valid;
  if (parsedSenderField.length > 0) {
    return { recipients: parsedSenderField, source: "from" };
  }

  const rawFrom = extractRawHeaderField(mail.rawHeaders, "From");
  const fromHeader = validateRecipientTokens(rawFrom).valid;
  if (fromHeader.length > 0) {
    return { recipients: fromHeader, source: "from" };
  }

  return { recipients: [], source: "none" };
}
