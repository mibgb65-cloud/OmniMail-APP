import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { INITIAL_ACCOUNTS } from "../../data/accounts";
import { setCurrentLanguage } from "../../i18n";
import type { LiveSyncProgress } from "../../state/syncProgress";
import type { EmailAccount } from "../../types/account";
import { SyncStatusPopover } from "./SyncStatusPopover";

let accounts: EmailAccount[] = [];
let syncProgressByAccount = new Map<string, LiveSyncProgress>();
const syncAccount = vi.fn();
const setOverlay = vi.fn();
vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts, setOverlay },
    desktopBridge: { syncProgressByAccount },
    triggerSyncAll: vi.fn(),
    triggerSyncAccount: syncAccount,
    toastStore: { pushToast: vi.fn() },
  }),
}));

it("保持连接健康时分别显示 SSE 在线和轮询降级，并提供同步操作", () => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  accounts = [
    {
      ...INITIAL_ACCOUNTS[0],
      id: "a",
      protocol: "jmap",
      status: "connected",
      jmapPushState: "sse_connected",
    },
    {
      ...INITIAL_ACCOUNTS[0],
      id: "b",
      protocol: "jmap",
      status: "connected",
      imapIdle: true,
      jmapPushState: "polling_fallback",
    },
  ];
  document.body.innerHTML =
    "<button id='anchor'></button><div id='mount'></div>";
  const root = createRoot(document.getElementById("mount")!);
  act(() =>
    root.render(
      <SyncStatusPopover
        open
        anchorRef={{ current: document.getElementById("anchor") }}
        onClose={() => {}}
      />,
    ),
  );
  try {
    const badges = [...document.querySelectorAll(".jmap-protocol-badge")];
    expect(badges.map((badge) => badge.textContent)).toEqual([
      "JMAP · 实时推送",
      "JMAP · 定时检查",
    ]);
    const fallbackRow = badges[1].closest(".jmap-sync-row");
    const buttons = Array.from(fallbackRow?.querySelectorAll("button") ?? []);
    expect(buttons.map((button) => button.textContent)).toEqual([
      "重新连接",
      "立即同步",
    ]);
    act(() => buttons[1].click());
    expect(syncAccount).toHaveBeenCalledWith("b");
  } finally {
    act(() => root.unmount());
    vi.unstubAllGlobals();
  }
});

it("正在同步且超过 15 秒时显示实时阶段耗时与慢同步快捷诊断操作", () => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  accounts = [
    {
      ...INITIAL_ACCOUNTS[0],
      id: "acc-slow",
      name: "QQ 邮箱 · work",
      status: "syncing",
    },
  ];
  syncProgressByAccount = new Map([
    [
      "acc-slow",
      {
        accountId: "acc-slow",
        status: "syncing",
        stage: "正在拉取收件箱邮件",
        current: 3,
        total: 10,
        mailbox: "INBOX",
        startedAt: Date.now() - 22_000,
      },
    ],
  ]);
  document.body.innerHTML =
    "<button id='anchor'></button><div id='mount'></div>";
  const root = createRoot(document.getElementById("mount")!);
  act(() =>
    root.render(
      <SyncStatusPopover
        open
        anchorRef={{ current: document.getElementById("anchor") }}
        onClose={() => {}}
      />,
    ),
  );
  try {
    expect(document.querySelector(".ssp-badge")?.textContent).toBe(
      "正在同步 1 个邮箱",
    );
    const stageText =
      document.querySelector(".ssp-syncing-stage")?.textContent ?? "";
    expect(stageText).toContain("正在拉取收件箱邮件");
    expect(stageText).toContain("INBOX");
    expect(stageText).toContain("(3/10)");
    expect(document.querySelector(".ssp-slow-sync-banner")).not.toBeNull();

    const logBtn = Array.from(document.querySelectorAll("button")).find(
      (btn) => btn.textContent === "查看同步日志",
    );
    expect(logBtn).toBeDefined();
    act(() => logBtn!.click());
    expect(setOverlay).toHaveBeenCalledWith({
      type: "diagnostics",
      accountId: "acc-slow",
    });
  } finally {
    syncProgressByAccount = new Map();
    act(() => root.unmount());
    vi.unstubAllGlobals();
  }
});
