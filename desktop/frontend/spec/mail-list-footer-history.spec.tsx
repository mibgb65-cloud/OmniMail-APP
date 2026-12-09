import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { MailListFooter } from "../src/components/mail/MailListFooter";
import { setCurrentLanguage } from "../src/i18n";
import { isFolderHistorySyncRunning } from "../src/state/historyMailDelta";
import type { FullSyncState } from "../src/types/fullSync";

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
  setCurrentLanguage("zh-CN");
});

it("触底且后台正在同步当前文件夹时复用 is-remote 样式展示同步提示，切走或完成后收敛为终结行", () => {
  const baseProps = {
    loadingMore: false,
    loadingRemoteOlder: false,
    loadMoreError: "",
    hasMore: false,
    hasRemoteMore: false,
    loadedCount: 120,
    displayTotal: 120,
    remoteTotalCount: 240,
    canManualBackfill: true,
    onRetry: vi.fn(),
    onManualLoadOlder: vi.fn(),
  };

  act(() =>
    root.render(<MailListFooter {...baseProps} backgroundHistorySyncing />),
  );
  expect(
    document.querySelector(".mail-list-status-pill.is-remote"),
  ).not.toBeNull();
  expect(
    document.querySelector(".mail-list-footer-spinner.is-accent"),
  ).not.toBeNull();
  expect(document.querySelector(".mail-list-end-line")).toBeNull();
  expect(document.body.textContent).toContain(
    "本地已显示 120 封 · 后台正在同步更早历史邮件…",
  );

  // 切换英文校验双语文案
  setCurrentLanguage("en-US");
  act(() =>
    root.render(<MailListFooter {...baseProps} backgroundHistorySyncing />),
  );
  expect(document.body.textContent).toContain(
    "120 local emails shown · Syncing earlier history in background…",
  );

  // 后台同步切走或完成后立即收敛回正常终结行
  setCurrentLanguage("zh-CN");
  act(() =>
    root.render(
      <MailListFooter {...baseProps} backgroundHistorySyncing={false} />,
    ),
  );
  expect(document.querySelector(".mail-list-status-pill.is-remote")).toBeNull();
  expect(document.querySelector(".mail-list-end-line")).not.toBeNull();
  expect(document.body.textContent).toContain("已显示全部 120 封邮件");
});

it("isFolderHistorySyncRunning 精确匹配单账号/统一收件箱及当前同步文件夹切换", () => {
  const runningInbox: FullSyncState = {
    accountId: "acc-qq",
    state: "running",
    includeJunk: false,
    currentFolder: "inbox",
    fetchedCount: 10,
    localSynced: 146,
    remoteTotal: 272,
    remainingMailboxes: 2,
  };
  const map = new Map<string, FullSyncState>([["acc-qq", runningInbox]]);

  // 统一收件箱与单账号收件箱均命中
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: null,
      activeFolder: "inbox",
      activeLabelId: null,
    }),
  ).toBe(true);
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: "acc-qq",
      activeFolder: "inbox",
      activeLabelId: null,
    }),
  ).toBe(true);

  // 其他账号或已发文件夹不命中
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: "acc-other",
      activeFolder: "inbox",
      activeLabelId: null,
    }),
  ).toBe(false);
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: null,
      activeFolder: "sent",
      activeLabelId: null,
    }),
  ).toBe(false);

  // 同步切到 sent 或完成时，inbox 立即收敛为 false
  map.set("acc-qq", { ...runningInbox, currentFolder: "sent" });
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: null,
      activeFolder: "inbox",
      activeLabelId: null,
    }),
  ).toBe(false);
  map.set("acc-qq", { ...runningInbox, state: "completed" });
  expect(
    isFolderHistorySyncRunning(map, {
      activeAccountId: null,
      activeFolder: "inbox",
      activeLabelId: null,
    }),
  ).toBe(false);
});
