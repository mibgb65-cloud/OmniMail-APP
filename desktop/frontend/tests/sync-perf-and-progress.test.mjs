import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import path from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";
import { parseMailDeltaEvent } from "../src/state/historyMailDelta.ts";
import { createMailDeltaCoalescer } from "../src/state/mailDeltaCoalescer.ts";
import { mergeMailOtp } from "../src/state/mailOtpMerge.ts";
import {
  isLiveSyncProgress,
  seedAccountSyncingProgress,
  upsertLiveSyncProgress,
} from "../src/state/syncProgress.ts";

const rootDir = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "..",
);

test("mailDeltaCoalescer 将高频批次事件去重合并为单次刷新", () => {
  const flushed = [];
  let scheduledCb = null;
  const coalescer = createMailDeltaCoalescer(
    (ids) => flushed.push(ids),
    250,
    (cb) => {
      scheduledCb = cb;
      return 1;
    },
    () => {
      scheduledCb = null;
    },
  );

  coalescer.push(["m-1", "m-2"]);
  coalescer.push(["m-2", "m-3"]);
  coalescer.push([]);
  assert.equal(flushed.length, 0);
  assert.notEqual(scheduledCb, null);

  scheduledCb();
  assert.deepEqual(flushed, [["m-1", "m-2", "m-3"]]);
});

test("mailDeltaCoalescer 聚合 addedIds/historyFolders 并准确区分纯历史与普通更新删除标记", () => {
  const flushed = [];
  let scheduledCb = null;
  const coalescer = createMailDeltaCoalescer(
    (ids, history, meta) => flushed.push({ ids, history, meta }),
    250,
    (cb) => {
      scheduledCb = cb;
      return 1;
    },
    () => {
      scheduledCb = null;
    },
  );

  // 批次 1：纯历史回填事件 -> hasNormalDelta=false
  coalescer.push(
    parseMailDeltaEvent({ accountId: "acc-1", historyFolders: ["inbox"] }),
  );
  scheduledCb();

  // 批次 2：普通 updatedIds/removedIds 与无关账号 historyFolders 同批 -> hasNormalDelta=true
  coalescer.push(
    parseMailDeltaEvent({ accountId: "acc-1", updatedIds: ["u-1"] }),
  );
  coalescer.push(
    parseMailDeltaEvent({ accountId: "acc-2", historyFolders: ["archive"] }),
  );
  scheduledCb();

  assert.deepEqual(flushed, [
    {
      ids: [],
      history: { "acc-1": ["inbox"] },
      meta: { hasNormalDelta: false },
    },
    {
      ids: [],
      history: { "acc-2": ["archive"] },
      meta: { hasNormalDelta: true },
    },
  ]);
});

test("mergeMailOtp 在列表轻量刷新时保留已加载正文 HTML 与原始邮件头", () => {
  const prev = [
    {
      id: "mail-1",
      subject: "Welcome",
      snippet: "摘要片段",
      rawHeaders: "From: sender@example.com\r\n",
      attachments: [],
      otp: { code: "654321", type: "login" },
      messages: [
        {
          id: "msg-1",
          sender: "Sender",
          senderEmail: "sender@example.com",
          time: "10:00",
          bodyParagraphs: ["完整正文第一段", "完整正文第二段"],
          bodyHtml: "<p>完整 HTML 正文</p>",
        },
      ],
    },
  ];
  const lightweightIncoming = [
    {
      id: "mail-1",
      subject: "Welcome",
      snippet: "摘要片段",
      rawHeaders: "",
      attachments: [],
      otp: undefined,
      messages: [
        {
          id: "msg-1",
          sender: "Sender",
          senderEmail: "sender@example.com",
          time: "10:00",
          bodyParagraphs: ["摘要片段"],
          bodyHtml: undefined,
        },
      ],
    },
  ];

  const merged = mergeMailOtp(prev, lightweightIncoming);
  assert.equal(merged[0].otp?.code, "654321");
  assert.equal(merged[0].rawHeaders, "From: sender@example.com\r\n");
  assert.equal(merged[0].messages[0].bodyHtml, "<p>完整 HTML 正文</p>");
  assert.deepEqual(merged[0].messages[0].bodyParagraphs, [
    "完整正文第一段",
    "完整正文第二段",
  ]);
});

test("LiveSyncProgress 支持 mailbox/startedAt 并在同轮同步阶段切换时保留起始耗时基准", () => {
  assert.equal(
    isLiveSyncProgress({
      accountId: "acc-1",
      status: "syncing",
      stage: "正在拉取收件箱邮件（2/8）",
      current: 2,
      total: 8,
      mailbox: "INBOX",
      startedAt: 1700000001000,
    }),
    true,
  );

  const m1 = seedAccountSyncingProgress(
    new Map(),
    "acc-1",
    "正在同步…",
    10_000,
  );
  const m2 = upsertLiveSyncProgress(
    m1,
    {
      accountId: "acc-1",
      status: "syncing",
      stage: "正在读取邮件文件夹…",
      current: 0,
      total: 0,
    },
    15_000,
  );
  assert.equal(m2.get("acc-1")?.startedAt, 10_000);
});

test("SyncTab 与 SyncingAccountRows 提供诊断日志直达入口且不含原生表单与 accounts[0]", () => {
  const syncTabSrc = readFileSync(
    path.join(rootDir, "src", "components", "settings", "SyncTab.tsx"),
    "utf8",
  );
  const syncingRowsSrc = readFileSync(
    path.join(rootDir, "src", "components", "shell", "SyncingAccountRows.tsx"),
    "utf8",
  );
  assert.match(syncTabSrc, /exportDiagnosticBundle/);
  assert.doesNotMatch(syncTabSrc, /accounts\[0\]/);
  assert.doesNotMatch(syncTabSrc, /<select\b|<input\s+type="(checkbox|radio)"/);
  assert.match(syncingRowsSrc, /reconnectSync/);
  assert.match(syncingRowsSrc, /exportDiagnosticBundle/);
  assert.doesNotMatch(syncingRowsSrc, /accounts\[0\]/);
});
