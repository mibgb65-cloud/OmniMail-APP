import assert from "node:assert/strict";
import { test } from "node:test";
import type { EmailAccount } from "../types/account.ts";
import { buildSyncChipModel } from "./syncChipModel.ts";

function sampleAccount(
  status: EmailAccount["status"] = "connected",
): EmailAccount {
  return {
    id: "acc-1",
    name: "Work",
    shortTag: "Work",
    email: "work@example.com",
    provider: "gmail",
    providerLabel: "Gmail",
    authMode: "oauth",
    status,
    unreadCount: 2,
    lastSyncedAt: "刚刚",
    senderName: "Work",
    replyTo: "",
    signature: "",
    imap: { host: "imap.gmail.com", port: 993, security: "SSL/TLS" },
    smtp: { host: "smtp.gmail.com", port: 465, security: "SSL/TLS" },
    imapIdle: true,
    offlineWindowDays: 90,
    indexedEmails: 100,
    storageMb: 12,
    attachmentCacheMb: 2,
  };
}

test("buildSyncChipModel 在全部已同步常态下收拢为纯图标提示，异常或同步中展开短文案", () => {
  const healthy = buildSyncChipModel({
    accounts: [sampleAccount("connected")],
    bannerMode: "none",
    syncLabel: "所有邮箱已同步",
    viewport: "wide",
    showJustDone: false,
    lang: "zh-CN",
  });
  assert.equal(healthy.tone, "healthy");
  assert.equal(healthy.compactIconOnly, true);
  assert.equal(healthy.text, "所有邮箱已同步");

  const syncing = buildSyncChipModel({
    accounts: [sampleAccount("syncing")],
    bannerMode: "none",
    syncLabel: "正在同步…",
    viewport: "wide",
    showJustDone: false,
    lang: "zh-CN",
  });
  assert.equal(syncing.tone, "syncing");
  assert.notEqual(syncing.compactIconOnly, true);

  const err = buildSyncChipModel({
    accounts: [sampleAccount("error")],
    bannerMode: "none",
    syncLabel: "同步部分受阻",
    viewport: "wide",
    showJustDone: false,
    lang: "zh-CN",
  });
  assert.equal(err.tone, "warning");
  assert.notEqual(err.compactIconOnly, true);
  assert.equal(err.opensPopover, true);

  const done = buildSyncChipModel({
    accounts: [sampleAccount("connected")],
    bannerMode: "none",
    syncLabel: "所有邮箱已同步",
    viewport: "wide",
    showJustDone: true,
    lang: "zh-CN",
  });
  assert.equal(done.tone, "done");
  assert.notEqual(done.compactIconOnly, true);
});
