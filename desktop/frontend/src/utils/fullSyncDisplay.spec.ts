import { expect, it } from "vitest";
import { setCurrentLanguage, t } from "../i18n";
import { mapFullSyncStateDTO } from "../services/accountFullSyncApi";
import { mapBackendSettings } from "../services/settingsMapper";
import {
  isFullSyncProgressPayload,
  normalizeFullSyncStatus,
  type FullSyncState,
} from "../types/fullSync";
import {
  calcFullSyncPercent,
  formatFullSyncFolder,
  formatFullSyncStatusText,
} from "./fullSyncDisplay";

function makeState(patch: Partial<FullSyncState> = {}): FullSyncState {
  return {
    accountId: "acc-1",
    state: "idle",
    includeJunk: false,
    fetchedCount: 0,
    localSynced: 120,
    remoteTotal: 400,
    remainingMailboxes: 2,
    ...patch,
  };
}

const fmt = (patch: Partial<FullSyncState>) =>
  formatFullSyncStatusText(makeState(patch), t);
const pct = (patch: Partial<FullSyncState>) =>
  calcFullSyncPercent(makeState(patch));

it("计算全量历史同步百分比并限制运行态上限为 99%", () => {
  expect(calcFullSyncPercent(undefined)).toBe(0);
  expect(pct({ state: "completed" })).toBe(100);
  expect(pct({ state: "running", localSynced: 200, remoteTotal: 400 })).toBe(
    50,
  );
  expect(pct({ state: "running", localSynced: 400, remoteTotal: 400 })).toBe(
    99,
  );
  expect(pct({ state: "running", localSynced: 0, remoteTotal: 0 })).toBe(15);
});

it("按当前语言格式化全量同步状态文案与文件夹名称，并统一全账户与进度条分母口径", () => {
  setCurrentLanguage("zh-CN");
  expect(formatFullSyncFolder("inbox", t)).toBe("收件箱");
  expect(formatFullSyncFolder("sent", t)).toBe("已发送");
  expect(
    fmt({
      state: "running",
      currentFolder: "inbox",
      localSynced: 150,
      remoteTotal: 500,
    }),
  ).toBe("正在拉取 收件箱 · 全账户已缓存 150 / 500 封");
  expect(
    fmt({
      state: "running",
      currentFolder: "inbox",
      currentFolderSynced: 120,
      currentFolderTotal: 120,
      localSynced: 146,
      remoteTotal: 272,
    }),
  ).toBe("正在拉取 收件箱（120 / 120 封）· 全账户 146 / 272 封");
  expect(
    fmt({
      state: "running",
      phase: "retrying",
      currentFolder: "inbox",
      lastError: "连接超时",
      localSynced: 146,
      remoteTotal: 272,
    }),
  ).toBe("正在重试 收件箱（连接超时）· 全账户已缓存 146 / 272 封");
  expect(fmt({ state: "paused", localSynced: 180, remoteTotal: 500 })).toBe(
    "已暂停 · 全账户本地 180 / 500 封",
  );
  expect(fmt({ state: "completed", localSynced: 500, remoteTotal: 500 })).toBe(
    "可拉取历史已同步（全账户共 500 封）",
  );

  setCurrentLanguage("en-US");
  expect(formatFullSyncFolder("archive", t)).toBe("Archive");
  expect(
    fmt({
      state: "running",
      currentFolder: "inbox",
      currentFolderSynced: 120,
      currentFolderTotal: 120,
      localSynced: 146,
      remoteTotal: 272,
    }),
  ).toBe("Syncing Inbox (120 / 120) · Account 146 / 272");
  expect(
    fmt({
      state: "running",
      phase: "retrying",
      currentFolder: "inbox",
      lastError: "IMAP timeout",
      localSynced: 146,
      remoteTotal: 272,
    }),
  ).toBe("Retrying Inbox (IMAP timeout) · Account 146 / 272 cached");
  expect(fmt({ state: "error", lastError: "IMAP timeout" })).toContain(
    "IMAP timeout",
  );

  // R2-P3-1：规则路由使 folderRemote(250) > 全账户 remote(200) 时，全账户文案分母与进度条一致保持 200
  const routed = makeState({
    state: "running",
    currentFolder: "inbox",
    currentFolderSynced: 250,
    currentFolderTotal: 250,
    localSynced: 120,
    remoteTotal: 200,
  });
  expect(calcFullSyncPercent(routed)).toBe(60);
  expect(formatFullSyncStatusText(routed, t)).toBe(
    "Syncing Inbox (250 / 250) · Account 120 / 200",
  );
  setCurrentLanguage("zh-CN");
  expect(formatFullSyncStatusText(routed, t)).toBe(
    "正在拉取 收件箱（250 / 250 封）· 全账户 120 / 200 封",
  );
});

it("向后兼容映射 FullSyncStateDTO 与校验载荷及离线缓存周期", () => {
  const base = {
    accountId: "acc-qq",
    state: "running",
    includeJunk: false,
    currentFolder: "inbox",
    fetchedCount: 10,
    localSynced: 146,
    remoteTotal: 272,
    remainingMailboxes: 2,
    lastError: "IMAP timeout",
    startedAt: 1000,
    updatedAt: 2000,
    completedAt: 0,
  };
  const mapped = mapFullSyncStateDTO({
    ...base,
    currentFolderSynced: 120,
    currentFolderTotal: 120,
    phase: "retrying",
  } as never);
  expect([
    mapped.currentFolderSynced,
    mapped.currentFolderTotal,
    mapped.phase,
  ]).toEqual([120, 120, "retrying"]);
  const legacy = mapFullSyncStateDTO(base as never);
  expect([
    legacy.currentFolderSynced,
    legacy.currentFolderTotal,
    legacy.phase,
  ]).toEqual([undefined, undefined, undefined]);

  expect(normalizeFullSyncStatus("running")).toBe("running");
  expect(normalizeFullSyncStatus("unknown")).toBe("idle");
  expect(
    isFullSyncProgressPayload({ accountId: "acc-1", state: "running" }),
  ).toBe(true);
  expect(isFullSyncProgressPayload({ accountId: "", state: "running" })).toBe(
    false,
  );
  expect(isFullSyncProgressPayload(null)).toBe(false);
  expect(
    mapBackendSettings({ offlineRetentionDays: 0 }).offlineRetentionDays,
  ).toBe(0);
  expect(
    mapBackendSettings({ offlineRetentionDays: 365 }).offlineRetentionDays,
  ).toBe(365);
  expect(
    mapBackendSettings({ offlineRetentionDays: 30 }).offlineRetentionDays,
  ).toBe(30);
  expect(
    mapBackendSettings({ offlineRetentionDays: 999 as never })
      .offlineRetentionDays,
  ).toBe(90);
});
