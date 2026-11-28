import { act, createContext, useContext, useEffect, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { OAuthFlowModal } from "../src/components/onboarding/OAuthFlowModal";
import { setCurrentLanguage } from "../src/i18n";
import type { LiveSyncProgress } from "../src/state/syncProgress";
import { useAccountConnectStore } from "../src/state/useAccountConnectStore";
import type { EmailAccount } from "../src/types/account";
import type { OverlayModal } from "../src/types/ui";

type OAuthEventHandler = (ev: { data: unknown }) => void;
const eventHandlers = new Map<string, Set<OAuthEventHandler>>();
const emitEvent = (name: string, data: unknown) => {
  for (const fn of eventHandlers.get(name) ?? []) fn({ data });
};
const startOAuthMock = vi.fn();
const cancelOAuthMock = vi.fn();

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
  openSafeExternalUrl: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  accountApi: {
    startOAuthFlow: (...args: unknown[]) => startOAuthMock(...args),
    cancelOAuthFlow: (...args: unknown[]) => cancelOAuthMock(...args),
    testConnection: vi.fn(),
    addAccount: vi.fn(),
  },
  parseBackendError: (err: unknown) => ({ code: "ERR", message: String(err) }),
}));

interface HarnessCtx {
  workspace: {
    screen: "onboarding" | "mail";
    accounts: EmailAccount[];
    overlay: OverlayModal;
    addAccount: (acc: EmailAccount) => void;
    refreshProfilesAndAccounts: () => Promise<void>;
    setOverlay: (ov: OverlayModal) => void;
    setScreen: (sc: "onboarding" | "mail") => void;
  };
  connectStore: ReturnType<typeof useAccountConnectStore>;
  toastStore: { pushToast: () => void };
}
const TestAppCtx = createContext<HarnessCtx | null>(null);
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestAppCtx)!,
}));

let pushSyncUpdate: (map: Map<string, LiveSyncProgress>) => void = () => {};
let refreshGate: () => Promise<void> = async () => {};
const snapshots: {
  overlay: OverlayModal;
  screen: string;
  store: ReturnType<typeof useAccountConnectStore>;
}[] = [];

const buildSyncMap = (accountId: string, current: number, total: number) =>
  new Map<string, LiveSyncProgress>([
    [
      accountId,
      { accountId, status: "syncing", stage: "INBOX", current, total },
    ],
  ]);

function OAuthRegressionHarness() {
  const [screen, setScreen] = useState<"onboarding" | "mail">("onboarding");
  const [overlay, setOverlay] = useState<OverlayModal>({
    type: "oauth-flow",
    provider: "outlook",
    stage: "waiting",
  });
  const [accounts, setAccounts] = useState<EmailAccount[]>([]);
  const [syncMap, setSyncMap] = useState(
    () => new Map<string, LiveSyncProgress>(),
  );
  useEffect(() => {
    pushSyncUpdate = setSyncMap;
  }, []);

  const workspace = {
    screen,
    accounts,
    overlay,
    addAccount: (acc: EmailAccount) => setAccounts((prev) => [...prev, acc]),
    refreshProfilesAndAccounts: () => refreshGate(),
    setOverlay: (ov: OverlayModal) => setOverlay(ov),
    setScreen: (sc: "onboarding" | "mail") => setScreen(sc),
  };
  const connectStore = useAccountConnectStore({
    workspace,
    desktopBridge: { syncProgressByAccount: syncMap },
    triggerSyncAccount: () => undefined,
  });
  useEffect(() => {
    snapshots.push({ overlay, screen, store: connectStore });
  });

  return (
    <TestAppCtx.Provider
      value={{ workspace, connectStore, toastStore: { pushToast: () => {} } }}
    >
      {overlay.type === "oauth-flow" ? (
        <OAuthFlowModal provider={overlay.provider} stage={overlay.stage} />
      ) : (
        <div data-testid="oauth-closed">closed</div>
      )}
    </TestAppCtx.Provider>
  );
}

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
  snapshots.length = 0;
  startOAuthMock.mockReset();
  cancelOAuthMock.mockReset();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("回调到达即时切换验证态、同步推送不重触发且授权成功后可靠关窗", async () => {
  startOAuthMock.mockResolvedValue({
    flowId: "flow-outlook-1",
    authUrl: "https://login.microsoftonline.com/common/oauth2/v2.0/authorize",
    expiresAt: Date.now() + 300_000,
  });
  let resolveRefresh: () => void = () => {};
  refreshGate = () => new Promise<void>((r) => (resolveRefresh = r));

  await act(async () => root.render(<OAuthRegressionHarness />));
  await act(async () => {
    await vi.advanceTimersByTimeAsync(30);
  });
  expect(startOAuthMock).toHaveBeenCalledTimes(1);
  const initialStore = snapshots[snapshots.length - 1]!.store;

  for (const cur of [5, 20]) {
    await act(async () => {
      pushSyncUpdate(buildSyncMap("bg", cur, 50));
      await vi.advanceTimersByTimeAsync(40);
    });
  }
  expect(snapshots[snapshots.length - 1]!.store.trackOAuthInitialSync).toBe(
    initialStore.trackOAuthInitialSync,
  );
  expect(startOAuthMock).toHaveBeenCalledTimes(1);

  await act(async () => {
    emitEvent("omnimail:account:oauth-progress", {
      flowId: "flow-outlook-1",
      phase: "verifying",
      email: "user@outlook.com",
    });
  });
  expect(document.body.textContent).toContain(
    "已收到浏览器授权，正在验证收发服务",
  );
  expect(document.body.textContent).toContain("user@outlook.com");
  expect(document.body.textContent).toContain("已授权");

  await act(async () => {
    emitEvent("omnimail:account:oauth-result", {
      flowId: "flow-outlook-1",
      ok: true,
      account: { id: "acc-out-1", name: "Outlook", email: "user@outlook.com" },
    });
    pushSyncUpdate(buildSyncMap("acc-out-1", 8, 40));
    await vi.advanceTimersByTimeAsync(40);
  });
  expect(startOAuthMock).toHaveBeenCalledTimes(1);

  await act(async () => {
    resolveRefresh();
    await Promise.resolve();
  });
  const latest = snapshots[snapshots.length - 1]!;
  expect(startOAuthMock).toHaveBeenCalledTimes(1);
  expect(cancelOAuthMock).not.toHaveBeenCalled();
  expect(latest.overlay).toEqual({ type: "none" });
  expect(latest.screen).toBe("mail");
  expect(latest.store.tasks.some((t) => t.accountId === "acc-out-1")).toBe(
    true,
  );
});
