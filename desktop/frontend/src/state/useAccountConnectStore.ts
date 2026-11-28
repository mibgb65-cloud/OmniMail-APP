import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { t } from "../i18n";
import { accountApi } from "../services/backendClient";
import type { EmailAccount, ProviderId } from "../types/account";
import type { OverlayModal } from "../types/ui";
import {
  createAccountConnectController,
  type StartCredentialConnectPayload,
} from "./accountConnectController";
import type { LiveSyncProgress } from "./syncProgress";

export {
  DONE_AUTO_DISMISS_MS,
  HANDSHAKE_STEP_INTERVAL_MS,
  MAX_VISIBLE_DOCK_CARDS,
  TASK_EXIT_MS,
  type AccountConnectTask,
  type ConnectDraftSnapshot,
  type ConnectTaskPhase,
  type ConnectTaskSource,
  type ManualImapDraftSnapshot,
  type ProviderGuideDraftSnapshot,
} from "./accountConnectTasks";

interface UseAccountConnectStoreDeps {
  workspace: {
    accounts: EmailAccount[];
    overlay: OverlayModal;
    addAccount: (account: EmailAccount) => void;
    refreshProfilesAndAccounts: () => Promise<unknown>;
    setOverlay: (ov: OverlayModal) => void;
  };
  desktopBridge: {
    syncProgressByAccount: ReadonlyMap<string, LiveSyncProgress>;
  };
  triggerSyncAccount: (accountId: string) => void;
}

export function useAccountConnectStore({
  workspace,
  desktopBridge,
  triggerSyncAccount,
}: UseAccountConnectStoreDeps) {
  const [controller] = useState(() =>
    createAccountConnectController({
      testConnection: accountApi.testConnection,
      addAccount: accountApi.addAccount,
      onAccountCreated: async (created) => {
        workspace.addAccount(created);
        await workspace.refreshProfilesAndAccounts();
      },
      setOverlay: workspace.setOverlay,
      triggerSyncAccount,
      getFailedFallbackText: () => t("onboarding.connectDockFailedFallback"),
    }),
  );

  useEffect(() => {
    controller.updateDeps({
      testConnection: accountApi.testConnection,
      addAccount: accountApi.addAccount,
      onAccountCreated: async (created) => {
        workspace.addAccount(created);
        await workspace.refreshProfilesAndAccounts();
      },
      setOverlay: workspace.setOverlay,
      triggerSyncAccount,
      getFailedFallbackText: () => t("onboarding.connectDockFailedFallback"),
    });
  }, [controller, workspace, triggerSyncAccount]);

  const [tasks, setTasks] = useState(() => controller.getTasks());
  const syncProgressRef = useRef(desktopBridge.syncProgressByAccount);

  useEffect(() => {
    const off = controller.subscribe(() => {
      setTasks(controller.getTasks());
    });
    return () => {
      off();
      controller.resetAllTasks();
    };
  }, [controller]);

  useEffect(() => {
    syncProgressRef.current = desktopBridge.syncProgressByAccount;
    controller.reconcileSync(
      desktopBridge.syncProgressByAccount,
      workspace.accounts,
    );
  }, [
    controller,
    desktopBridge.syncProgressByAccount,
    workspace.accounts,
    tasks.length,
  ]);

  const activeRestoreTaskId =
    workspace.overlay.type === "provider-guide" ||
    workspace.overlay.type === "manual-imap"
      ? workspace.overlay.restoreTaskId
      : undefined;

  useEffect(() => {
    controller.releaseUnusedRestores(activeRestoreTaskId);
  }, [controller, activeRestoreTaskId]);

  const getTask = useCallback(
    (taskId?: string) => controller.getTask(taskId),
    [controller],
  );
  const startCredentialConnect = useCallback(
    (payload: StartCredentialConnectPayload) =>
      controller.startCredentialConnect(payload),
    [controller],
  );
  const trackOAuthInitialSync = useCallback(
    (params: {
      accountId: string;
      provider: ProviderId;
      accountName: string;
      email: string;
    }) => controller.trackOAuthInitialSync(params),
    [controller],
  );
  const expandFailedTask = useCallback(
    (taskId: string) => controller.expandFailedTask(taskId),
    [controller],
  );
  const retrySyncIssue = useCallback(
    (taskId: string) =>
      controller.retrySyncIssue(taskId, syncProgressRef.current),
    [controller],
  );
  const pauseAutoDismiss = useCallback(
    (taskId: string) => controller.pauseAutoDismiss(taskId),
    [controller],
  );
  const resumeAutoDismiss = useCallback(
    (taskId: string) => controller.resumeAutoDismiss(taskId),
    [controller],
  );
  const dismissTask = useCallback(
    (taskId: string) => controller.dismissTask(taskId),
    [controller],
  );
  const resetAllTasks = useCallback(
    () => controller.resetAllTasks(),
    [controller],
  );

  return useMemo(
    () => ({
      tasks,
      getTask,
      startCredentialConnect,
      trackOAuthInitialSync,
      expandFailedTask,
      retrySyncIssue,
      pauseAutoDismiss,
      resumeAutoDismiss,
      dismissTask,
      resetAllTasks,
    }),
    [
      tasks,
      getTask,
      startCredentialConnect,
      trackOAuthInitialSync,
      expandFailedTask,
      retrySyncIssue,
      pauseAutoDismiss,
      resumeAutoDismiss,
      dismissTask,
      resetAllTasks,
    ],
  );
}
