import type { SenderIdentity } from "../../bindings/omnimail/internal/search/models";
import type { FolderId, MailItem } from "../types/mail";
import { isValidEmailAddress } from "../utils/replyTarget";

export type { SenderIdentity };

export function senderOf(
  mail: Pick<MailItem, "senderName" | "senderEmail">,
): SenderIdentity {
  return {
    name: mail.senderName.trim(),
    email: mail.senderEmail.trim().toLowerCase(),
  };
}

export function senderKey(sender: SenderIdentity) {
  return JSON.stringify([
    sender.name.trim(),
    sender.email.trim().toLowerCase(),
  ]);
}

export function validSender(sender: SenderIdentity) {
  return (
    isValidEmailAddress(sender.email) &&
    sender.email.length <= 254 &&
    Array.from(sender.name).length <= 200 &&
    !/\p{Cc}/u.test(sender.name)
  );
}

export function supportsSenderGroups(folder: FolderId) {
  return !["sent", "drafts", "scheduled", "outbox"].includes(folder);
}

export function messageCount(rows: MailItem[]) {
  return rows.reduce((sum, mail) => sum + (mail.senderGroup?.count ?? 1), 0);
}

// 浏览器演示数据在本地筛选，桌面版由 SQLite 在分页前计算。
export function groupPreviewMails(
  mails: MailItem[],
  rules: SenderIdentity[],
  focus?: SenderIdentity,
) {
  if (focus)
    return mails.filter(
      (mail) => senderKey(senderOf(mail)) === senderKey(focus),
    );
  if (!rules.length) return mails;
  const enabled = new Set(rules.map(senderKey));
  const heads = new Map<string, number>();
  const result: MailItem[] = [];
  for (const mail of mails) {
    const key = senderKey(senderOf(mail));
    const index = heads.get(key);
    if (index === undefined) {
      if (enabled.has(key)) heads.set(key, result.length);
      result.push(mail);
      continue;
    }
    const head = result[index];
    const group = head.senderGroup ?? { count: 1, unread: Number(head.unread) };
    result[index] = {
      ...head,
      senderGroup: {
        count: group.count + 1,
        unread: group.unread + Number(mail.unread),
      },
    };
  }
  return result;
}
