import { act, createContext, useContext, useEffect, useState } from "react";
import { OAuthFlowModal } from "../src/components/onboarding/OAuthFlowModal";
import type { ConnectionTestReport } from "../src/services/backendClient";
import type { LiveSyncProgress } from "../src/state/syncProgress";
import { useAccountConnectStore } from "../src/state/useAccountConnectStore";
import type { EmailAccount, ProviderId } from "../src/types/account";
import type { OverlayModal, WorkspaceScreen } from "../src/types/ui";

export type OAuthEventHandler = (ev: { data: unknown }) => void;

export const OUTLOOK_ALIAS_PROBE_REPORT: ConnectionTestReport = {
  ok: false,
  summary: "主别名为第三方邮箱，禁止 SMTP 发信",
  discoveredMailboxes: 6,
  steps: [
    {
      stage: "dns",
      label: "DNS 解析与端口连通",
      ok: true,
      durationMs: 18,
      detail: "OK",
    },
    {
      stage: "tls",
      label: "TLS 安全握手与证书",
      ok: true,
      durationMs: 39,
      detail: "TLS 1.3",
    },
    {
      stage: "imap",
      label: "IMAP 收件认证与目录",
      ok: true,
      durationMs: 112,
      detail: "6 folders",
    },
    {
      stage: "smtp",
      label: "SMTP 发件认证校验",
      ok: false,
      durationMs: 95,
      detail: "535 5.7.3 Auth unsuccessful",
      suggestion:
        "请前往 account.live.com/names/manage 添加 @outlook.com 主别名",
    },
  ],
};

export interface OAuthHarnessContextValue {
  workspace: {
    screen: WorkspaceScreen;
    accounts: EmailAccount[];
    overlay: OverlayModal;
    addAccount: (acc: EmailAccount) => void;
    refreshProfilesAndAccounts: () => Promise<void>;
    setOverlay: (ov: OverlayModal) => void;
    setScreen: (sc: WorkspaceScreen) => void;
  };
  connectStore: ReturnType<typeof useAccountConnectStore>;
  toastStore: { pushToast: () => void };
}

export const TestOAuthAppCtx = createContext<OAuthHarnessContextValue | null>(
  null,
);

export function useTestOAuthApp() {
  const ctx = useContext(TestOAuthAppCtx);
  if (!ctx) throw new Error("Missing TestOAuthAppCtx");
  return ctx;
}

export interface OAuthHarnessSnapshot {
  overlay: OverlayModal;
  screen: WorkspaceScreen;
  store: ReturnType<typeof useAccountConnectStore>;
}

export const oauthHarnessControl: {
  pushSyncUpdate: (map: Map<string, LiveSyncProgress>) => void;
  refreshGate: () => Promise<void>;
  snapshots: OAuthHarnessSnapshot[];
} = {
  pushSyncUpdate: () => {},
  refreshGate: async () => {},
  snapshots: [],
};

export function buildLiveSyncMap(
  accountId: string,
  status: LiveSyncProgress["status"],
  current: number,
  total: number,
) {
  return new Map<string, LiveSyncProgress>([
    [accountId, { accountId, status, stage: "INBOX", current, total }],
  ]);
}

export function OAuthRegressionHarness({
  initialProvider = "gmail",
}: {
  initialProvider?: ProviderId;
}) {
  const [screen, setScreen] = useState<WorkspaceScreen>("onboarding");
  const [overlay, setOverlay] = useState<OverlayModal>({
    type: "oauth-flow",
    provider: initialProvider,
    stage: "waiting",
  });
  const [accounts, setAccounts] = useState<EmailAccount[]>([]);
  const [syncMap, setSyncMap] = useState(
    () => new Map<string, LiveSyncProgress>(),
  );
  useEffect(() => {
    oauthHarnessControl.pushSyncUpdate = setSyncMap;
  }, []);

  const workspace = {
    screen,
    accounts,
    overlay,
    addAccount: (acc: EmailAccount) => setAccounts((prev) => [...prev, acc]),
    refreshProfilesAndAccounts: () => oauthHarnessControl.refreshGate(),
    setOverlay: (ov: OverlayModal) => setOverlay(ov),
    setScreen: (sc: WorkspaceScreen) => setScreen(sc),
  };
  const connectStore = useAccountConnectStore({
    workspace,
    desktopBridge: { syncProgressByAccount: syncMap },
    triggerSyncAccount: () => undefined,
  });
  useEffect(() => {
    oauthHarnessControl.snapshots.push({
      overlay,
      screen,
      store: connectStore,
    });
  });

  return (
    <TestOAuthAppCtx.Provider
      value={{ workspace, connectStore, toastStore: { pushToast: () => {} } }}
    >
      {overlay.type === "oauth-flow" ? (
        <OAuthFlowModal
          provider={overlay.provider}
          stage={overlay.stage}
          overlay={overlay}
        />
      ) : (
        <div data-testid="oauth-closed">closed</div>
      )}
    </TestOAuthAppCtx.Provider>
  );
}

export async function authorizeFromModal() {
  const button = [...document.querySelectorAll("button")].find((node) =>
    node.textContent?.includes("打开浏览器授权"),
  );
  if (!button) throw new Error("缺少打开浏览器授权按钮");
  await act(async () => button.click());
}
