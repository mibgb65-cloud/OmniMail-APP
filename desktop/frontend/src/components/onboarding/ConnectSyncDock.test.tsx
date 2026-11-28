import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";
import { ConnectSyncDock } from "./ConnectSyncDock";

const dismissMock = vi.fn();
const expandFailedMock = vi.fn();
const retrySyncMock = vi.fn();
const pauseMock = vi.fn();
const resumeMock = vi.fn();
const setOverlayMock = vi.fn();

let mockTasks: AccountConnectTask[] = [];
let mockMinimized = false;

vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    workspace: { setOverlay: setOverlayMock },
    composeStore: {
      draft: mockMinimized ? { id: "draft-1", minimized: true } : null,
    },
    connectStore: {
      get tasks() {
        return mockTasks;
      },
      dismissTask: dismissMock,
      expandFailedTask: expandFailedMock,
      retrySyncIssue: retrySyncMock,
      pauseAutoDismiss: pauseMock,
      resumeAutoDismiss: resumeMock,
    },
  }),
}));

const makeTask = (
  id: string,
  phase: AccountConnectTask["phase"],
  extra: Partial<AccountConnectTask> = {},
): AccountConnectTask => ({
  id,
  source: "provider-guide",
  provider: "qq",
  accountName: `账号-${id}`,
  email: `${id}@qq.com`,
  phase,
  handshakeStepIndex: 2,
  syncCurrent: 75,
  syncTotal: 150,
  ...extra,
});

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  mockTasks = [];
  mockMinimized = false;
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("渲染全部 5 种状态与多任务折叠胶囊，且在最小化 ComposeDock 时开启避让标记", async () => {
  mockMinimized = true;
  mockTasks = [
    makeTask("t1", "testing"),
    makeTask("t2", "syncing"),
    makeTask("t3", "done"),
    makeTask("t4", "connect-failed", { errorMessage: "IMAP 授权码错误" }),
    makeTask("t5", "sync-issue", {
      accountId: "acc-5",
      errorMessage: "部分邮件文件夹同步失败",
    }),
  ];

  await act(async () => {
    root.render(<ConnectSyncDock />);
  });

  const dock = document.querySelector(".connect-sync-dock");
  expect(dock?.getAttribute("data-has-compose-dock")).toBe("true");
  expect(dock?.getAttribute("aria-label")).toContain("后台账号连接");

  const visibleBefore = document.querySelectorAll(".connect-sync-card");
  expect(visibleBefore.length).toBe(3);

  const overflowBtn = document.querySelector(
    ".connect-sync-dock-overflow",
  ) as HTMLButtonElement | null;
  expect(overflowBtn?.textContent).toContain("+2 项后台连接任务");

  await act(async () => {
    overflowBtn?.click();
  });

  const allCards = Array.from(document.querySelectorAll(".connect-sync-card"));
  expect(allCards.length).toBe(5);
  expect(allCards[0]?.getAttribute("data-phase")).toBe("testing");
  expect(allCards[0]?.textContent).toContain("3/4 IMAP");
  expect(allCards[1]?.textContent).toContain("50%");
  expect(allCards[1]?.textContent).toContain("已处理 75 / 150 封收件箱邮件");
  expect(allCards[2]?.textContent).toContain("已就绪 · 首次同步完成");
  expect(allCards[3]?.getAttribute("role")).toBe("alert");
  expect(allCards[3]?.textContent).toContain("IMAP 授权码错误");
  expect(allCards[4]?.textContent).toContain("账号已接入，无需重填密码");
});

it("失败态点击展开修改或卡片本体触发回填，点击右上角关闭按钮不会误触发整卡展开", async () => {
  mockTasks = [
    makeTask("fail-1", "connect-failed", { errorMessage: "连接超时" }),
    makeTask("issue-1", "sync-issue", { accountId: "acc-issue" }),
  ];

  await act(async () => {
    root.render(<ConnectSyncDock />);
  });

  const failCard = document.querySelector(
    '.connect-sync-card[data-phase="connect-failed"]',
  ) as HTMLElement;
  const closeBtn = failCard.querySelector(
    ".csd-close-btn",
  ) as HTMLButtonElement;
  const editBtn = failCard.querySelector(
    ".csd-btn-danger",
  ) as HTMLButtonElement;

  await act(async () => {
    closeBtn.click();
  });
  expect(dismissMock).toHaveBeenCalledWith("fail-1");
  expect(expandFailedMock).not.toHaveBeenCalled();

  await act(async () => {
    editBtn.click();
  });
  expect(expandFailedMock).toHaveBeenCalledTimes(1);
  expect(expandFailedMock).toHaveBeenCalledWith("fail-1");

  const detailBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("查看详情"),
  );
  const retryBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("重试同步"),
  );
  await act(async () => {
    detailBtn?.click();
    retryBtn?.click();
  });
  expect(setOverlayMock).toHaveBeenCalledWith({
    type: "diagnostics",
    accountId: "acc-issue",
  });
  expect(retrySyncMock).toHaveBeenCalledWith("issue-1");
});
