import { Events } from "@wailsio/runtime";
import { useEffect, useMemo, useRef, useState } from "react";
import { t } from "../i18n";
import {
  accountApi,
  museMailApi,
  workBuddyMailApi,
  type AccountOAuthProgressEvent,
  type AccountOAuthResultEvent,
} from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type { MuseStatus } from "../types/muse";
import type { OverlayModal, WorkspaceScreen } from "../types/ui";
import type { WorkBuddyAccount } from "../types/workbuddy";
import {
  createAccountConnectController,
  type ConnectControllerDeps,
  type StartCredentialConnectPayload,
  type StartMuseConnectPayload,
  type StartWorkBuddyConnectPayload,
} from "./accountConnectController";
import type { OAuthSessionState, OAuthUiStage } from "./oauthConnectBridge";
import { isWailsDesktop } from "./storageHelpers";
import type { LiveSyncProgress } from "./syncProgress";
import type { useToasts } from "./useToasts";

export * from "./accountConnectTasks";
export type {
  OAuthSessionState,
  OAuthUiStage,
  StartCredentialConnectPayload,
  StartMuseConnectPayload,
  StartWorkBuddyConnectPayload,
};

interface UseAccountConnectStoreDeps {
  workspace: {
    screen?: WorkspaceScreen;
    accounts: EmailAccount[];
    overlay: OverlayModal;
    addAccount: (account: EmailAccount) => void;
    refreshProfilesAndAccounts: () => Promise<unknown>;
    setOverlay: (ov: OverlayModal) => void;
    setScreen?: (next: WorkspaceScreen) => void;
  };
  desktopBridge: {
    syncProgressByAccount: ReadonlyMap<string, LiveSyncProgress>;
  };
  triggerSyncAccount: (accountId: string) => void;
  pushToast?: ReturnType<typeof useToasts>["pushToast"];
  workBuddyStore?: {
    applyConnectedAccount: (acc: WorkBuddyAccount) => Promise<boolean>;
    refreshMessages: () => Promise<boolean>;
  };
  museStore?: {
    applyConnectedStatus: (next: MuseStatus) => Promise<boolean>;
    refreshThreads: () => Promise<boolean>;
  };
}

function buildDeps(p: UseAccountConnectStoreDeps): ConnectControllerDeps {
  return {
    testConnection: accountApi.testConnection,
    addAccount: accountApi.addAccount,
    onAccountCreated: async (created) => {
      p.workspace.addAccount(created);
      await p.workspace.refreshProfilesAndAccounts();
    },
    setOverlay: p.workspace.setOverlay,
    getOverlay: () => p.workspace.overlay,
    getScreen: () => p.workspace.screen ?? "mail",
    setScreen: p.workspace.setScreen,
    refreshProfilesAndAccounts: p.workspace.refreshProfilesAndAccounts,
    notifyOutlookReceiveOnly: () =>
      p.pushToast?.({
        tone: "warning",
        title: t("onboarding.oauthOutlookReceiveOnlyTitle"),
        detail: t("onboarding.oauthOutlookReceiveOnlyDetail"),
      }),
    triggerSyncAccount: p.triggerSyncAccount,
    getFailedFallbackText: () => t("onboarding.connectDockFailedFallback"),
    startOAuthFlow: accountApi.startOAuthFlow,
    cancelOAuthFlow: accountApi.cancelOAuthFlow,
    connectWorkBuddy: workBuddyMailApi.connectAccount,
    applyWorkBuddyConnected: (acc) =>
      p.workBuddyStore
        ? p.workBuddyStore.applyConnectedAccount(acc)
        : Promise.resolve(true),
    retryWorkBuddySync: () =>
      p.workBuddyStore
        ? p.workBuddyStore.refreshMessages()
        : Promise.resolve(false),
    verifyMuse: museMailApi.verifyConnection,
    confirmMuse: museMailApi.confirmConnection,
    applyMuseConnected: (st) =>
      p.museStore
        ? p.museStore.applyConnectedStatus(st)
        : Promise.resolve(true),
    retryMuseSync: () =>
      p.museStore ? p.museStore.refreshThreads() : Promise.resolve(false),
  };
}

export function useAccountConnectStore(props: UseAccountConnectStoreDeps) {
  const { workspace, desktopBridge } = props;
  const [controller] = useState(() =>
    createAccountConnectController(buildDeps(props)),
  );

  useEffect(() => {
    controller.updateDeps(buildDeps(props));
  });

  const [snap, setSnap] = useState(() => ({
    tasks: controller.getTasks(),
    oauthSession: controller.getOAuthSession(),
  }));
  const syncProgressRef = useRef(desktopBridge.syncProgressByAccount);

  useEffect(() => {
    const offSub = controller.subscribe(() => {
      setSnap({
        tasks: controller.getTasks(),
        oauthSession: controller.getOAuthSession(),
      });
    });
    let offProgress: () => void = () => {};
    let offResult: () => void = () => {};
    if (isWailsDesktop()) {
      offProgress = Events.On("omnimail:account:oauth-progress", (ev) => {
        if (ev.data)
          controller.handleOAuthProgress(ev.data as AccountOAuthProgressEvent);
      });
      offResult = Events.On("omnimail:account:oauth-result", (ev) => {
        if (ev.data)
          controller.handleOAuthResult(ev.data as AccountOAuthResultEvent);
      });
    }
    return () => {
      offProgress();
      offResult();
      offSub();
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
    snap.tasks.length,
  ]);

  const ov = workspace.overlay;
  const activeRestoreTaskId =
    ov.type === "provider-guide" ||
    ov.type === "manual-imap" ||
    ov.type === "oauth-flow" ||
    ov.type === "workbuddy-connect" ||
    ov.type === "muse-connect"
      ? ov.restoreTaskId
      : undefined;

  useEffect(() => {
    controller.releaseUnusedRestores(activeRestoreTaskId);
  }, [controller, activeRestoreTaskId]);

  return useMemo(
    () => ({
      tasks: snap.tasks,
      oauthSession: snap.oauthSession,
      getTask: controller.getTask,
      ensureOAuthSession: controller.ensureOAuthSession,
      cancelWaitingOAuthSession: controller.cancelWaitingOAuthSession,
      startCredentialConnect: controller.startCredentialConnect,
      startWorkBuddyConnect: controller.startWorkBuddyConnect,
      startMuseConnect: controller.startMuseConnect,
      trackOAuthInitialSync: controller.trackOAuthInitialSync,
      expandFailedTask: controller.expandFailedTask,
      retrySyncIssue: (taskId: string) =>
        controller.retrySyncIssue(taskId, syncProgressRef.current),
      pauseAutoDismiss: controller.pauseAutoDismiss,
      resumeAutoDismiss: controller.resumeAutoDismiss,
      dismissTask: controller.dismissTask,
      resetAllTasks: controller.resetAllTasks,
    }),
    [controller, snap.oauthSession, snap.tasks],
  );
}
