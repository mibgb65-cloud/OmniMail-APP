import type { MailItem } from "../types/mail";

export const MAX_CHAT_HTML_CACHE = 150;

export function setBoundedRecord<T>(
  prev: Record<string, T>,
  key: string,
  value: T,
  max = MAX_CHAT_HTML_CACHE,
  protectedKeys?: ReadonlySet<string>,
): Record<string, T> {
  const next: Record<string, T> = { ...prev };
  if (key in next) {
    delete next[key];
  }
  next[key] = value;
  const keys = Object.keys(next);
  let overflow = keys.length - max;
  if (overflow > 0) {
    for (const candidate of keys) {
      if (overflow <= 0) break;
      if (candidate === key || protectedKeys?.has(candidate)) continue;
      delete next[candidate];
      overflow -= 1;
    }
  }
  return next;
}

export function findDemoFallbackHtml(
  mails: readonly MailItem[] | undefined,
  mailId: string,
): string {
  if (!mails || !mailId) return "";
  const direct = mails.find((m) => m.id === mailId);
  if (direct) {
    return direct.messages.find((msg) => msg.bodyHtml)?.bodyHtml ?? "";
  }
  for (const mail of mails) {
    const matched = mail.messages.find((msg) => msg.id === mailId);
    if (matched?.bodyHtml) return matched.bodyHtml;
  }
  return "";
}
