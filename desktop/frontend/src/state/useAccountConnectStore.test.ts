import assert from "node:assert/strict";
import { test } from "node:test";
import type { ConnectionTestReport } from "../services/backendClient.ts";
import type { OverlayModal } from "../types/ui.ts";
import { createAccountConnectController } from "./accountConnectController.ts";
import {
  makeBaseAccount,
  makeConnectReq,
  makeManualDraft,
  makeProbeReport,
  makeQqDraft,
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
  const id = ctl.startCredentialConnect({
    draft,
    req: makeConnectReq(draft.email, draft.secret),
    accountName: "工作 QQ",
  });
  const dupId = ctl.startCredentialConnect({
    draft,
    req: makeConnectReq("demo@qq.com", draft.secret),
    accountName: "工作 QQ",
  });
  assert.equal(dupId, id);
  assert.equal(ctl.getTasks().length, 1);

  t.mock.timers.tick(620);
  assert.equal(ctl.getTask(id)?.handshakeStepIndex, 2);

  resolveProbe(makeProbeReport({ ok: true }));
  await Promise.resolve();
  await Promise.resolve();
  assert.equal(ctl.getTask(id)?.phase, "syncing");
  assert.equal(ctl.getTask(id)?.draft, undefined);

  const progress = new Map<string, LiveSyncProgress>([
    [
      "acc-1",
      {
        accountId: "acc-1",
        status: "syncing",
        stage: "正在同步收件箱邮件…",
        current: 75,
        total: 150,
      },
    ],
  ]);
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
    testConnection: async () =>
      makeProbeReport({
        ok: false,
        summary: "TLS 证书校验失败",
        untrustedCertSha256: "SHA256_SELF_SIGNED_FP_9988",
        steps: [
          {
            stage: "dns",
            label: "DNS",
            ok: true,
            durationMs: 12,
            detail: "OK",
          },
          {
            stage: "tls",
            label: "TLS",
            ok: false,
            durationMs: 25,
            detail: "自签名证书",
            suggestion: "请核验并固定服务器证书指纹",
          },
        ],
      }),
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

  const failed = ctl.getTask(id);
  assert.equal(failed?.phase, "connect-failed");
  assert.equal(failed?.errorMessage, "请核验并固定服务器证书指纹");
  assert.equal(
    failed?.draft?.kind === "manual-imap" && failed.draft.detectedCert,
    "SHA256_SELF_SIGNED_FP_9988",
  );

  ctl.expandFailedTask(id);
  assert.deepEqual(opened, { type: "manual-imap", restoreTaskId: id });
  const restored = ctl.getTask(id);
  const restoredDraftRef = restored?.draft;
  assert.equal(
    restoredDraftRef?.kind === "manual-imap" && restoredDraftRef.form.password,
    "super-secret-password",
  );

  ctl.releaseUnusedRestores(undefined);
  assert.equal(ctl.getTask(id), undefined);
  assert.equal(restored?.draft, undefined);
  assert.equal(
    restoredDraftRef?.kind === "manual-imap" && restoredDraftRef.form.password,
    "",
  );
});
