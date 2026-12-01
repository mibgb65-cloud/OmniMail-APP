import assert from "node:assert/strict";
import test from "node:test";
import {
  buildDemoChatDetail,
  buildDemoChatList,
} from "../src/data/chatDemoQueries.ts";

const ACCOUNTS = [
  {
    id: "acc-work",
    name: "Work",
    shortTag: "工作",
    email: "me@omnimail.dev",
    provider: "imap",
    providerLabel: "IMAP",
    status: "connected",
  },
];

const CONTACTS = [
  {
    id: "ct-lin",
    name: "林哲",
    email: "linzhe@acme.io",
    alternateEmails: ["zhe.lin@gmail.com"],
    avatarText: "林",
    avatarTone: "blue",
    company: "Acme Cloud",
    title: "系统架构师",
    sourceAccountId: "acc-work",
    sourceTag: "工作",
    groups: ["核心架构组"],
    vip: true,
    blocked: false,
    mailCount: 12,
    lastContactText: "10:30",
  },
];

const MAILS = [
  {
    id: "m-1",
    threadId: "thr-1",
    accountId: "acc-work",
    accountTag: "工作",
    provider: "imap",
    folder: "sent",
    senderName: "我",
    senderEmail: "me@omnimail.dev",
    avatarText: "我",
    avatarTone: "blue",
    recipients: "林哲 <linzhe@acme.io>",
    subject: "Q2 网关设计评审",
    snippet: "初稿请查收",
    timeText: "10:15",
    fullTimeText: "2026-12-01 10:15",
    receivedAtUnixMs: 1000,
    unread: false,
    starred: false,
    labels: [],
    attachments: [],
    messages: [
      {
        id: "m-1",
        senderName: "我",
        senderEmail: "me@omnimail.dev",
        recipients: "林哲 <linzhe@acme.io>",
        timeText: "10:15",
        bodyParagraphs: ["林哲你好，初稿请查收。"],
      },
    ],
  },
  {
    id: "m-2",
    threadId: "thr-2",
    accountId: "acc-work",
    accountTag: "工作",
    provider: "imap",
    folder: "inbox",
    senderName: "Zhe Personal",
    senderEmail: "zhe.lin@gmail.com",
    avatarText: "Z",
    avatarTone: "indigo",
    recipients: "我 <me@omnimail.dev>",
    subject: "Re: Q2 网关设计评审",
    snippet: "两点确认",
    timeText: "10:30",
    fullTimeText: "2026-12-01 10:30",
    receivedAtUnixMs: 2000,
    unread: true,
    starred: false,
    labels: [],
    attachments: [],
    messages: [
      {
        id: "m-2",
        senderName: "Zhe Personal",
        senderEmail: "zhe.lin@gmail.com",
        recipients: "我 <me@omnimail.dev>",
        timeText: "10:30",
        bodyParagraphs: [
          "周五 18:00 前确认：",
          "1. 灰度流量比例是否先按 15% 推进？",
          "On Mon, me@omnimail.dev wrote:",
          "> 初稿请查收",
        ],
      },
    ],
  },
  {
    id: "m-grp",
    threadId: "thr-grp",
    accountId: "acc-work",
    accountTag: "工作",
    provider: "imap",
    folder: "inbox",
    senderName: "林哲",
    senderEmail: "linzhe@acme.io",
    avatarText: "林",
    avatarTone: "blue",
    recipients: "我 <me@omnimail.dev>",
    cc: "陈瑶 <chenyao@acme.io>",
    subject: "多端联调排期",
    snippet: "周三联调",
    timeText: "11:00",
    fullTimeText: "2026-12-01 11:00",
    receivedAtUnixMs: 3000,
    unread: true,
    starred: false,
    labels: [],
    attachments: [],
    messages: [
      {
        id: "m-grp",
        senderName: "林哲",
        senderEmail: "linzhe@acme.io",
        recipients: "我 <me@omnimail.dev>",
        cc: "陈瑶 <chenyao@acme.io>",
        timeText: "11:00",
        bodyParagraphs: ["各位，周三下午联调。"],
      },
    ],
  },
  {
    id: "m-bot",
    threadId: "thr-bot",
    accountId: "acc-work",
    accountTag: "工作",
    provider: "imap",
    folder: "inbox",
    senderName: "GitHub",
    senderEmail: "noreply@github.com",
    avatarText: "G",
    avatarTone: "slate",
    recipients: "我 <me@omnimail.dev>",
    subject: "[GitHub] CI Passed",
    snippet: "All checks green",
    timeText: "11:05",
    fullTimeText: "2026-12-01 11:05",
    receivedAtUnixMs: 4000,
    unread: true,
    starred: false,
    labels: [],
    attachments: [],
    messages: [
      {
        id: "m-bot",
        senderName: "GitHub",
        senderEmail: "noreply@github.com",
        recipients: "我 <me@omnimail.dev>",
        timeText: "11:05",
        bodyParagraphs: ["All checks green."],
      },
    ],
  },
];

test("联系人对话聚合：多邮箱别名归一、三人自动升群、通知隔离与引用剥离", () => {
  const list = buildDemoChatList(MAILS, CONTACTS, ACCOUNTS, { tab: "direct" });
  assert.equal(list.directCount, 1);
  assert.equal(list.groupCount, 1);
  assert.equal(list.automatedCount, 1);
  assert.equal(list.items[0].peerKey, "contact:ct-lin");
  assert.equal(list.items[0].totalCount, 2);

  const detail = buildDemoChatDetail(
    "contact:ct-lin",
    MAILS,
    CONTACTS,
    ACCOUNTS,
  );
  assert.ok(detail);
  assert.equal(detail.messages.length, 2);
  assert.equal(detail.messages[1].viaAliasEmail, "zhe.lin@gmail.com");
  assert.equal(detail.messages[1].hasTrimmedQuote, true);
  assert.equal(detail.pendingReply?.questions.length, 1);
});
