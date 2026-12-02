import { expect, it } from "vitest";
import { setCurrentLanguage, t } from "../i18n";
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

it("计算全量历史同步百分比并限制运行态上限为 99%", () => {
  expect(calcFullSyncPercent(undefined)).toBe(0);
  expect(calcFullSyncPercent(makeState({ state: "completed" }))).toBe(100);
  expect(
    calcFullSyncPercent(
      makeState({ state: "running", localSynced: 200, remoteTotal: 400 }),
    ),
  ).toBe(50);
  expect(
    calcFullSyncPercent(
      makeState({ state: "running", localSynced: 400, remoteTotal: 400 }),
    ),
  ).toBe(99);
  expect(
    calcFullSyncPercent(
      makeState({ state: "running", localSynced: 0, remoteTotal: 0 }),
    ),
  ).toBe(15);
});

it("按当前语言格式化全量同步状态文案与文件夹名称", () => {
  setCurrentLanguage("zh-CN");
  expect(formatFullSyncFolder("inbox", t)).toBe("收件箱");
  expect(formatFullSyncFolder("sent", t)).toBe("已发送");
  expect(
    formatFullSyncStatusText(
      makeState({
        state: "running",
        currentFolder: "inbox",
        localSynced: 150,
        remoteTotal: 500,
      }),
      t,
    ),
  ).toContain("150 / 500");
  expect(
    formatFullSyncStatusText(
      makeState({ state: "paused", localSynced: 180, remoteTotal: 500 }),
      t,
    ),
  ).toContain("已暂停");
  expect(
    formatFullSyncStatusText(
      makeState({ state: "completed", localSynced: 500, remoteTotal: 500 }),
      t,
    ),
  ).toContain("全部历史已同步（共 500 封）");

  setCurrentLanguage("en-US");
  expect(formatFullSyncFolder("archive", t)).toBe("Archive");
  expect(
    formatFullSyncStatusText(
      makeState({ state: "error", lastError: "IMAP timeout" }),
      t,
    ),
  ).toContain("IMAP timeout");
  setCurrentLanguage("zh-CN");
});

it("校验全量同步事件载荷与离线缓存周期映射（含 0 全部历史与 365 最近一年）", () => {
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
