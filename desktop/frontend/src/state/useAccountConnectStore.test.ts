import assert from "node:assert/strict";
import { test } from "node:test";
import type { ConnectionTestReport } from "../services/backendClient.ts";
import type { OverlayModal } from "../types/ui.ts";
import type { WorkBuddyAccount } from "../types/workbuddy.ts";
import { createAccountConnectController } from "./accountConnectController.ts";
import {
  makeBaseAccount,
  makeConnectReq,
  makeManualDraft,
  makeMuseBoundStatus,
  makeProbeReport,
  makeQqDraft,
  makeSelfSignedProbeReport,
  makeWorkBuddyAccount,
} from "./accountConnectTestFixtures.ts";
import type { LiveSyncProgress } from "./syncProgress.ts";

test("完整状态流转：testing -> syncing -> done -> 悬停暂停恢复 -> 3500ms 淡出", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"] });
  let resolveProbe!: (v: ConnectionTestReport) => void;
  const createdAcc = makeBaseAccount();
  const ctl = createAccountConnectController({
    testConnection: () => new Promise((r) => (resolveProbe = r)),
    addAccount: async () => createdAcc,
    onAccountCreated: () => undefined,
    setOverlay: () => undefined,
    triggerSyncAccount: () => undefined,
  });

  const draft = makeQqDraft();
  const req = makeConnectReq("demo@qq.com", draft.secret);
  const id = ctl.startCredentialConnect({ draft, req, accountName: "工作 QQ" });
  assert.equal(
    ctl.startCredentialConnect({ draft, req, accountName: "工作 QQ" }),
    id,
  );

  t.mock.timers.tick(620);
  assert.equal(ctl.getTask(id)?.handshakeStepIndex, 2);

  resolveProbe(makeProbeReport({ ok: true }));
  await Promise.resolve();
  await Promise.resolve();
  assert.equal(ctl.getTask(id)?.phase, "syncing");
  assert.equal(ctl.getTask(id)?.draft, undefined);

  const progress = new Map<string, LiveSyncProgress>();
  progress.set("acc-1", {
    accountId: "acc-1",
    status: "syncing",
    stage: "INBOX",
    current: 75,
    total: 150,
  });
  ctl.reconcileSync(progress, [createdAcc]);
  assert.equal(ctl.getTask(id)?.syncCurrent, 75);

  progress.set("acc-1", {
    accountId: "acc-1",
    status: "done",
    stage: "邮箱同步已完成",
    current: 150,
    total: 150,
  });
  ctl.reconcileSync(progress, [createdAcc]);
  assert.equal(ctl.getTask(id)?.phase, "done");

  t.mock.timers.tick(2000);
  ctl.pauseAutoDismiss(id);
  t.mock.timers.tick(5000);
  assert.equal(ctl.getTask(id)?.exiting ?? false, false);

  ctl.resumeAutoDismiss(id);
  t.mock.timers.tick(1500);
  assert.equal(ctl.getTask(id)?.exiting, true);
  t.mock.timers.tick(180);
  assert.equal(ctl.getTasks().length, 0);
});

test("握手失败回填闭环：写入自签证书指纹并打开带 restoreTaskId 的原弹窗", async () => {
  let opened: OverlayModal = { type: "none" };
  const ctl = createAccountConnectController({
    testConnection: async () => makeSelfSignedProbeReport(),
    addAccount: async () => makeBaseAccount(),
    onAccountCreated: () => undefined,
    setOverlay: (ov) => (opened = ov),
    triggerSyncAccount: () => undefined,
  });

  const draft = makeManualDraft();
  const id = ctl.startCredentialConnect({
    draft,
    req: makeConnectReq(draft.form.email, draft.form.password, "imap"),
    accountName: "内网邮局",
  });
  await new Promise((r) => setTimeout(r, 0));

  assert.equal(ctl.getTask(id)?.phase, "connect-failed");
  ctl.expandFailedTask(id);
  assert.deepEqual(opened, { type: "manual-imap", restoreTaskId: id });
  const restoredDraftRef = ctl.getTask(id)?.draft;
  ctl.releaseUnusedRestores(undefined);
  assert.equal(
    restoredDraftRef?.kind === "manual-imap" && restoredDraftRef.form.password,
    "",
  );
});

test("WorkBuddy 与 Muse Mail 接入流转：testing -> syncing -> done 退出，失败恢复原弹窗", async (t) => {
  t.mock.timers.enable({ apis: ["setTimeout", "setInterval", "Date"] });
  let opened: OverlayModal = { type: "none" };
  let resolveWb!: (acc: WorkBuddyAccount) => void;
  let resolveWbSync!: (ok: boolean) => void;
  let wbFail = false;
  let museFail = false;

  const ctl = createAccountConnectController({
    testConnection: async () => makeProbeReport(),
    addAccount: async () => makeBaseAccount(),
    onAccountCreated: () => undefined,
    setOverlay: (ov) => (opened = ov),
    triggerSyncAccount: () => undefined,
    connectWorkBuddy: () =>
      wbFail
        ? Promise.reject(new Error("[ERR_WB_GATEWAY_FAILED]"))
        : new Promise((r) => (resolveWb = r)),
    applyWorkBuddyConnected: () => new Promise((r) => (resolveWbSync = r)),
    verifyMuse: async () => {
      if (museFail) throw new Error("[ERR_MUSE_NOT_ENABLED]");
      return { email: "agent@muse.ai" };
    },
    confirmMuse: async (name) => makeMuseBoundStatus({ accountName: name }),
    applyMuseConnected: async () => true,
  });

  const wbId = ctl.startWorkBuddyConnect({
    flowId: "wb-1",
    detectedEmail: "agent@workbuddy.cn",
    accountName: "智能体助手",
    mailboxStatus: "running",
  });
  assert.equal(ctl.getTask(wbId)?.phase, "testing");
  resolveWb(makeWorkBuddyAccount({ accountName: "智能体助手" }));
  await Promise.resolve();
  assert.equal(ctl.getTask(wbId)?.phase, "syncing");
  resolveWbSync(true);
  await Promise.resolve();
  assert.equal(ctl.getTask(wbId)?.phase, "done");
  t.mock.timers.tick(3500);
  t.mock.timers.tick(180);
  assert.equal(ctl.getTasks().length, 0);

  wbFail = true;
  const wbFailId = ctl.startWorkBuddyConnect({
    flowId: "wb-2",
    detectedEmail: "fail@workbuddy.cn",
    accountName: "WB",
    mailboxStatus: "running",
  });
  await Promise.resolve();
  assert.equal(ctl.getTask(wbFailId)?.phase, "connect-failed");
  ctl.expandFailedTask(wbFailId);
  assert.deepEqual(opened, {
    type: "workbuddy-connect",
    restoreTaskId: wbFailId,
  });

  const museOkId = ctl.startMuseConnect({
    loginStage: "login_open",
    verifiedEmail: "",
    accountName: "Muse",
  });
  for (let i = 0; i < 4; i++) await Promise.resolve();
  assert.equal(ctl.getTask(museOkId)?.phase, "done");
  t.mock.timers.tick(3500);
  t.mock.timers.tick(180);
  assert.equal(ctl.getTasks().length, 0);

  museFail = true;
  const museFailId = ctl.startMuseConnect({
    loginStage: "login_open",
    verifiedEmail: "",
    accountName: "Muse",
  });
  for (let i = 0; i < 2; i++) await Promise.resolve();
  assert.equal(ctl.getTask(museFailId)?.phase, "connect-failed");
  ctl.expandFailedTask(museFailId);
  assert.deepEqual(opened, { type: "muse-connect", restoreTaskId: museFailId });
});
