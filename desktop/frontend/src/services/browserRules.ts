import type { MailItem } from "../types/mail";
import type { InboxRule } from "../types/workspace";
import { isCloudId } from "../state/cloudFolders";

import { matchesTree } from "./browserConditions";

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
    return matchesTree(mail, conditions, rule.matchMode);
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
