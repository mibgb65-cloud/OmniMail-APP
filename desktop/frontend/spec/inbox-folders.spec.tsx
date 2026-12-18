import { expect, it } from "vitest";
import { buildInboxRuleDraft } from "../src/components/overlays/ruleEditorMeta";
import { INITIAL_MAILS } from "../src/data/mails";
import { applyBrowserRule, matchingInbox } from "../src/services/browserRules";
import {
  folderTree,
  folderPath,
  type CloudFolder,
} from "../src/state/cloudFolders";
import type { MailItem } from "../src/types/mail";

function folder(path: string, delimiter: string): CloudFolder {
  return {
    accountId: "a",
    id: `imap:${path}`,
    path,
    delimiter,
    selectable: true,
    canCreate: true,
    present: true,
  };
}

it("尊重服务器的层级分隔符，保留没有列出父级的路径", () => {
  const child = folder("客户.北京", ".");
  const parent = folder("客户", ".");
  const orphan = folder("其他/北京", "/");
  const flat = folder("a.b", "");
  const tree = folderTree([child, parent, orphan, flat]);
  expect(tree.map((n) => n.folder)).toEqual([parent, orphan, flat]);
  expect(tree[0].children.map((n) => n.folder)).toEqual([child]);
  expect(folderPath(child)).toBe("客户 / 北京");
  expect(folderPath(flat)).toBe("a.b");
});

const fields = {
  name: "订单",
  accountScope: "a",
  conditionField: "sender_domain",
  conditionValue: "@Example.test",
  actionType: "move",
  actionTarget: "imap:orders",
  stopMatching: true,
};

it("域名精确匹配限定本邮箱和收件箱，已有邮件重复执行时不会再次移动", () => {
  const rule = buildInboxRuleDraft(undefined, fields, "zh-CN");
  const original: MailItem = {
    ...INITIAL_MAILS[0],
    id: "first",
    accountId: "a",
    folder: "inbox",
    senderEmail: "buyer@example.test",
  };
  const mails: MailItem[] = [
    original,
    { ...original, id: "other", accountId: "b" },
    { ...original, id: "sent", folder: "sent" },
    { ...original, id: "sub", senderEmail: "buyer@cn.example.test" },
  ];
  const matched = matchingInbox(rule, mails);
  expect(matched).toEqual([original]);
  const moved = applyBrowserRule(original, rule);
  expect(original.folder).toBe("inbox");
  expect(moved.folder).toBe("imap:orders");
  expect(matchingInbox(rule, [moved])).toHaveLength(0);
});

it("编辑发件人规则保留优先级、额外条件和附加操作", () => {
  const rule = buildInboxRuleDraft(undefined, fields, "zh-CN");
  rule.priority = 30;
  rule.conditions?.push({
    field: "subject",
    operator: "contains",
    value: "invoice",
  });
  rule.actions?.push({ type: "star", target: "" });
  const newer = buildInboxRuleDraft(
    rule,
    {
      ...fields,
      conditionField: "sender_email",
      conditionValue: "Customer@example.test",
    },
    "zh-CN",
  );
  expect(newer.priority).toBe(30);
  const original: MailItem = {
    ...INITIAL_MAILS[0],
    accountId: "a",
    folder: "inbox",
    senderEmail: "customer@EXAMPLE.test",
    subject: "Invoice 42",
    starred: false,
  };
  expect(
    matchingInbox(newer, [
      original,
      { ...original, subject: "sample" },
      {
        ...original,
        senderName: original.senderEmail,
        senderEmail: "other@example.test",
      },
    ]),
  ).toEqual([original]);
  expect(applyBrowserRule(original, newer)).toMatchObject({
    folder: fields.actionTarget,
    starred: true,
  });
});
