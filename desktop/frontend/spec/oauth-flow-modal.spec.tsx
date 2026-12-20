import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import {
  authorizeFromModal,
  buildLiveSyncMap,
  oauthHarnessControl,
  OAuthRegressionHarness,
  OUTLOOK_ALIAS_PROBE_REPORT,
  useTestOAuthApp,
  type OAuthEventHandler,
} from "./oauthFlowTestHarness";

const eventHandlers = new Map<string, Set<OAuthEventHandler>>();
const emitEvent = (name: string, data: unknown) => {
  for (const fn of eventHandlers.get(name) ?? []) fn({ data });
};
const startOAuthMock = vi.fn();
const cancelOAuthMock = vi.fn();
const openExternalMock = vi.fn();

vi.mock("@wailsio/runtime", () => ({
  Events: {
    On: (name: string, fn: OAuthEventHandler) => {
      const bucket = eventHandlers.get(name) ?? new Set<OAuthEventHandler>();
      bucket.add(fn);
      eventHandlers.set(name, bucket);
      return () => bucket.delete(fn);
    },
  },
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/desktopActions", () => ({
  openSafeExternalUrl: (...args: unknown[]) => openExternalMock(...args),
}));
vi.mock("../src/services/backendClient", () => ({
  accountApi: {
    startOAuthFlow: (...args: unknown[]) => startOAuthMock(...args),
    cancelOAuthFlow: (...args: unknown[]) => cancelOAuthMock(...args),
    testConnection: vi.fn(),
    addAccount: vi.fn(),
  },
  museMailApi: { verifyConnection: vi.fn(), confirmConnection: vi.fn() },
  workBuddyMailApi: { connectAccount: vi.fn() },
  parseBackendError: (err: unknown) => ({ code: "ERR", message: String(err) }),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useTestOAuthApp() }));

let root: Root;
beforeEach(() => {
  vi.useFakeTimers();
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  eventHandlers.clear();
  oauthHarnessControl.snapshots.length = 0;
  oauthHarnessControl.refreshGate = async () => {};
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

const latestSnap = () =>
  oauthHarnessControl.snapshots[oauthHarnessControl.snapshots.length - 1]!;

it("收到 oauth-progress 立即自动关闭弹窗缩小至 testing 浮卡，成功后原位转为 syncing 直至 done", async () => {
  startOAuthMock.mockResolvedValue({
    flowId: "flow-gmail-1",
    authUrl: "https://accounts.google.com/o/oauth2/v2/auth",
    expiresAt: Date.now() + 300_000,
  });

  await act(async () =>
    root.render(<OAuthRegressionHarness initialProvider="gmail" />),
  );
  expect(startOAuthMock).not.toHaveBeenCalled();
  await authorizeFromModal();
  expect(startOAuthMock).toHaveBeenCalledTimes(1);

  await act(async () => {
    emitEvent("omnimail:account:oauth-progress", {
      flowId: "flow-gmail-1",
      provider: "gmail",
      phase: "verifying",
      email: "rehsandholm@gmail.com",
    });
  });

  expect(latestSnap().overlay).toEqual({ type: "none" });
  expect(latestSnap().screen).toBe("mail");
  expect(cancelOAuthMock).not.toHaveBeenCalled();
  expect(latestSnap().store.tasks).toHaveLength(1);
  const testingTask = latestSnap().store.tasks[0]!;
  expect(testingTask.source).toBe("oauth");
  expect(testingTask.phase).toBe("testing");
  expect(testingTask.email).toBe("rehsandholm@gmail.com");

  await act(async () => {
    emitEvent("omnimail:account:oauth-result", {
      flowId: "flow-gmail-1",
      provider: "gmail",
      ok: true,
      account: {
        id: "acc-gm-1",
        name: "Gmail",
        email: "rehsandholm@gmail.com",
      },
    });
  });
  expect(latestSnap().store.tasks).toHaveLength(1);
  expect(latestSnap().store.tasks[0]!.id).toBe(testingTask.id);
  expect(latestSnap().store.tasks[0]!.phase).toBe("syncing");
  expect(latestSnap().store.tasks[0]!.accountId).toBe("acc-gm-1");

  await act(async () => {
    oauthHarnessControl.pushSyncUpdate(
      buildLiveSyncMap("acc-gm-1", "done", 24, 24),
    );
  });
  expect(latestSnap().store.tasks[0]!.phase).toBe("done");
});

it("协议探测失败原位转为 connect-failed，展开排查保持步骤 2 已授权、渲染 4 步报告与管理主别名且隐藏 Client ID", async () => {
  startOAuthMock.mockResolvedValue({
    flowId: "flow-outlook-2",
    authUrl: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
    expiresAt: Date.now() + 300_000,
  });

  await act(async () =>
    root.render(<OAuthRegressionHarness initialProvider="outlook" />),
  );
  await authorizeFromModal();
  await act(async () => {
    emitEvent("omnimail:account:oauth-progress", {
      flowId: "flow-outlook-2",
      provider: "outlook",
      phase: "verifying",
      email: "1915992742@qq.com",
    });
  });
  await act(async () => {
    emitEvent("omnimail:account:oauth-result", {
      flowId: "flow-outlook-2",
      provider: "outlook",
      ok: false,
      email: "1915992742@qq.com",
      failurePhase: "probe",
      actionKind: "outlook_manage_alias",
      errorMessage: "主别名为第三方邮箱，禁止 SMTP 发信",
      report: OUTLOOK_ALIAS_PROBE_REPORT,
    });
  });

  const failedTask = latestSnap().store.tasks[0]!;
  expect(failedTask.phase).toBe("connect-failed");
  expect(failedTask.handshakeStepIndex).toBe(3);

  await act(async () => {
    latestSnap().store.expandFailedTask(failedTask.id);
  });

  expect(startOAuthMock).toHaveBeenCalledTimes(1);
  const text = document.body.textContent ?? "";
  expect(text).toContain("已授权，收发连接测试失败");
  expect(text).toContain("已授权");
  expect(text).toContain("SMTP 发件认证校验");
  expect(text).toContain("管理主别名");
  expect(text).not.toContain("前往设置填写 Client ID");
});

it("当 startOAuthFlow 直接缺少 Client ID 报错（failurePhase: config）时展示前往设置填写 Client ID 按钮", async () => {
  startOAuthMock.mockRejectedValue(
    new Error("ERR_INVALID_INPUT: 当前构建未预置 Outlook OAuth Client ID"),
  );

  await act(async () =>
    root.render(<OAuthRegressionHarness initialProvider="outlook" />),
  );
  await authorizeFromModal();
  await act(async () => {
    await Promise.resolve();
  });

  expect(document.body.textContent).toContain("前往设置填写 Client ID");
});
