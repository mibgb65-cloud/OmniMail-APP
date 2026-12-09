import type { MailItem } from "../types/mail";

function hasHydratedDetail(mail: MailItem): boolean {
  if (mail.messages.length > 1 || Boolean(mail.rawHeaders)) return true;
  const first = mail.messages[0];
  if (!first) return false;
  if (first.bodyHtml) return true;
  const text = first.bodyParagraphs.join("\n").trim();
  return text !== "" && text !== mail.snippet.trim();
}

export function mergeMailOtp(previous: MailItem[], incoming: MailItem[]) {
  // 列表接口仅返回轻量摘要；保留刚到的验证码及已加载的阅读器详情正文，避免二次刷列表清空正文闪烁。
  const prevById = new Map(previous.map((mail) => [mail.id, mail]));
  if (!prevById.size) return incoming;
  return incoming.map((mail) => {
    const prev = prevById.get(mail.id);
    if (!prev) return mail;
    const keepOtp = !mail.otp && prev.otp ? prev.otp : mail.otp;
    const keepBody = hasHydratedDetail(prev) && !hasHydratedDetail(mail);
    if (keepOtp === mail.otp && !keepBody) return mail;
    return {
      ...mail,
      ...(keepOtp ? { otp: keepOtp } : {}),
      ...(keepBody
        ? {
            messages: prev.messages,
            attachments:
              mail.attachments.length > 0 ? mail.attachments : prev.attachments,
            rawHeaders: prev.rawHeaders,
          }
        : {}),
    };
  });
}
