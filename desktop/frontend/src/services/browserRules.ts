import type { MailItem } from "../types/mail";
import type { InboxRule } from "../types/workspace";
import { isCloudId } from "../state/cloudFolders";

type Condition = NonNullable<InboxRule["conditions"]>[number];

function matches(mail: MailItem, condition: Condition) {
  const value = condition.value.trim().toLowerCase();
  const address = mail.senderEmail.trim().toLowerCase();
  let text: string;
  switch (condition.field) {
    case "sender_email":
      return address === value;
    case "sender_domain":
      return address.split("@")[1] === value.replace(/^@/, "");
    case "sender":
    case "from":
      text = mail.senderName + " " + address;
      break;
    case "subject":
      text = mail.subject;
      break;
    case "recipient":
    case "to":
      text = mail.recipients + " " + (mail.cc ?? "");
      break;
    case "body":
      text =
        mail.messages.flatMap((m) => m.bodyParagraphs).join("\n") ||
        mail.snippet;
      break;
    case "has_attachment":
      return mail.attachments.length > 0;
    case "attachment_ext":
      return mail.attachments.some(
        (a) =>
          a.ext.toLowerCase().replace(/^\./, "") === value.replace(/^\./, ""),
      );
    default:
      return false;
  }
  text = text.toLowerCase();
  switch (condition.operator) {
    case "equals":
      return text === value;
    case "not_contains":
      return !text.includes(value);
    case "starts_with":
      return text.startsWith(value);
    case "ends_with":
      return text.endsWith(value);
    default:
      return text.includes(value);
  }
}

// 浏览器演示和交互测试使用当前工作区样本，桌面端由 Go 在整个收件箱中匹配。
export function matchingInbox(rule: InboxRule, mails: MailItem[]) {
  const conditions = rule.conditions?.length
    ? rule.conditions
    : [
        {
          field: rule.conditionField,
          value: rule.conditionValue,
          operator: rule.conditionOperator,
        },
      ];
  return mails.filter((mail) => {
    if (
      mail.folder !== "inbox" ||
      (rule.accountScope !== "all" && mail.accountId !== rule.accountScope)
    )
      return false;
    const test = (condition: Condition) => matches(mail, condition);
    return rule.matchMode === "OR"
      ? conditions.some(test)
      : conditions.every(test);
  });
}

export function applyBrowserRule(mail: MailItem, rule: InboxRule) {
  const next = { ...mail };
  const actions = rule.actions?.length
    ? rule.actions
    : [{ type: rule.actionType, target: rule.actionTarget }];
  for (const action of actions) {
    switch (action.type) {
      case "move":
        if (isCloudId(action.target) && rule.accountScope === mail.accountId)
          next.folder = action.target;
        break;
      case "archive":
        next.folder = "archive";
        break;
      case "delete":
        next.folder = "trash";
        break;
      case "mark_read":
        next.unread = false;
        break;
      case "star":
        next.starred = true;
        break;
      case "add_label":
        next.labels = [...new Set([...next.labels, action.target])];
        break;
    }
  }
  return next;
}
