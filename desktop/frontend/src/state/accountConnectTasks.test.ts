import assert from "node:assert/strict";
import { test } from "node:test";
import type { ConnectionTestReport } from "../services/backendClient.ts";
import { createAccountConnectController } from "./accountConnectController.ts";
import {
  makeBaseAccount,
  makeConnectReq,
  makeProbeReport,
  makeQqDraft,
} from "./accountConnectTestFixtures.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

test("隐私红线与跨空间隔离：零 WebStorage 访问，dismiss 与 resetAllTasks 清零凭据并废弃旧异步结果", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"] });
  const forbidStorage = new Proxy(
    {},
    {
      get() {
        throw new Error("禁止访问持久化存储");
      },
      set() {
        throw new Error("禁止写入持久化存储");
      },
    },
  );
  const prevLocal = globalThis.localStorage;
  const prevSession = globalThis.sessionStorage;
  Object.defineProperty(globalThis, "localStorage", {
    value: forbidStorage,
    configurable: true,
  });
  Object.defineProperty(globalThis, "sessionStorage", {
    value: forbidStorage,
    configurable: true,
  });

  try {
    let resolveStaleProbe!: (v: ConnectionTestReport) => void;
    let addedCount = 0;
    const ctl = createAccountConnectController({
      testConnection: () => new Promise((r) => (resolveStaleProbe = r)),
      addAccount: async () => (++addedCount, makeBaseAccount()),
      onAccountCreated: () => undefined,
      setOverlay: () => undefined,
      triggerSyncAccount: () => undefined,
    });
    const id = ctl.startCredentialConnect({
      draft: makeQqDraft(),
      req: makeConnectReq("a@qq.com", "sec-1111"),
      accountName: "QQ",
    });
    const draftRef = ctl.getTask(id)?.draft;
    ctl.resetAllTasks();
    assert.equal(draftRef?.kind === "provider-guide" && draftRef.secret, "");

    resolveStaleProbe(makeProbeReport({ ok: true }));
    await Promise.resolve();
    await Promise.resolve();
    assert.equal(addedCount, 0);
    assert.equal(ctl.getTasks().length, 0);

    // 失败卡点击关闭按钮后立即清空内存凭据
    const ctl2 = createAccountConnectController({
      testConnection: async () =>
        makeProbeReport({ ok: false, summary: "认证未通过" }),
      addAccount: async () => makeBaseAccount(),
      onAccountCreated: () => undefined,
      setOverlay: () => undefined,
      triggerSyncAccount: () => undefined,
    });
    const failId = ctl2.startCredentialConnect({
      draft: makeQqDraft(),
      req: makeConnectReq("b@qq.com", "sec-2222"),
      accountName: "QQ-B",
    });
    await Promise.resolve();
    const failDraft = ctl2.getTask(failId)?.draft;
    ctl2.dismissTask(failId);
    assert.equal(ctl2.getTask(failId)?.draft, undefined);
    assert.equal(failDraft?.kind === "provider-guide" && failDraft.secret, "");
    t.mock.timers.tick(180);
    assert.equal(ctl2.getTasks().length, 0);
  } finally {
    Object.defineProperty(globalThis, "localStorage", {
      value: prevLocal,
      configurable: true,
    });
    Object.defineProperty(globalThis, "sessionStorage", {
      value: prevSession,
      configurable: true,
    });
  }
});

test("OAuth 首次同步异常转 sync-issue，重试同步屏蔽旧快照并支持空收件箱防僵尸卡兜底", () => {
  const retried: string[] = [];
  const ctl = createAccountConnectController({
    testConnection: async () => makeProbeReport(),
    addAccount: async () => makeBaseAccount(),
    onAccountCreated: () => undefined,
    setOverlay: () => undefined,
    triggerSyncAccount: (id) => retried.push(id),
  });
  const id = ctl.trackOAuthInitialSync({
    accountId: "acc-oauth",
    provider: "gmail",
    accountName: "Gmail",
    email: "me@gmail.com",
  });
  const map = new Map<string, LiveSyncProgress>([
    [
      "acc-oauth",
      {
        accountId: "acc-oauth",
        status: "partial",
        stage: "部分邮件文件夹同步失败",
        current: 12,
        total: 20,
      },
    ],
  ]);
  ctl.reconcileSync(map, []);
  assert.equal(ctl.getTask(id)?.phase, "sync-issue");

  ctl.retrySyncIssue(id, map);
  assert.deepEqual(retried, ["acc-oauth"]);
  ctl.reconcileSync(map, []);
  assert.equal(ctl.getTask(id)?.phase, "syncing");

  map.set("acc-oauth", {
    accountId: "acc-oauth",
    status: "done",
    stage: "邮箱同步已完成",
    current: 20,
    total: 20,
  });
  ctl.reconcileSync(map, []);
  assert.equal(ctl.getTask(id)?.phase, "done");

  // 防僵尸卡：空邮箱已变为 connected 且具备有效 lastSyncedAt
  const emptyId = ctl.trackOAuthInitialSync({
    accountId: "acc-empty",
    provider: "outlook",
    accountName: "Outlook",
    email: "empty@outlook.com",
  });
  ctl.reconcileSync(new Map(), [
    makeBaseAccount({
      id: "acc-empty",
      status: "connected",
      lastSyncedAt: "刚刚",
    }),
  ]);
  assert.equal(ctl.getTask(emptyId)?.phase, "done");
});
