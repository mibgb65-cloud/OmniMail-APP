import { useCallback, useEffect, useRef, useState } from "react";
import { getCurrentLanguage, isSyncLabelActive, t } from "../i18n";
import type { EmailAccount } from "../types/account";
import type { LanguageCode } from "../types/settings";
import {
  applyAccountStatusToList,
  applySyncProgressToAccounts,
  buildAccountStatusPatch,
  deriveAccountSyncState,
  normalizeAccountRuntimeStatus,
  resolveIdleSyncLabel,
  type AccountStatusEvent,
} from "./accountSyncState";
import { useDesktopRuntimeEvents } from "./desktopActions";
import type { DesktopBridgeDeps } from "./desktopBridgeTypes";
import { useMailDeltaCoalescer } from "./mailDeltaCoalescer";
import {
  seedAccountSyncingProgress,
  upsertLiveSyncProgress,
  type LiveSyncProgress,
} from "./syncProgress";
import { switchTrayProfile } from "./trayProfile";
import { useDesktopBootstrap } from "./useDesktopBootstrap";
import { useDesktopStorageOps } from "./useDesktopStorageOps";
import { useMailtoIntentQueue } from "./useMailtoIntentQueue";

export function useDesktopBridge(deps: DesktopBridgeDeps) {
  const storageOps = useDesktopStorageOps(
    deps.settings,
    deps.refreshProfilesAndAccounts,
    deps.onNotificationReady,
  );
  const [bootstrapReady, setBootstrapReady] = useState(false);
  const [profileHydrating, setProfileHydrating] = useState(false);
  const [syncProgressByAccount, setSyncProgressByAccount] = useState(
    () => new Map<string, LiveSyncProgress>(),
  );
  const runtimeRef = useRef({
    accounts: deps.accounts,
    manualSyncPending: deps.manualSyncPending,
    syncLabel: deps.syncLabel,
  });

  useEffect(() => {
    runtimeRef.current = {
      accounts: deps.accounts,
      manualSyncPending: deps.manualSyncPending,
      syncLabel: deps.syncLabel,
    };
  }, [deps.accounts, deps.manualSyncPending, deps.syncLabel]);

  const mailtoQueue = useMailtoIntentQueue({
    ready: bootstrapReady,
    hydrating: profileHydrating,
    screen: deps.screen,
    setScreen: deps.setScreen,
    activeProfileId: deps.activeProfileId,
    activeProfileLocked: Boolean(deps.activeProfile?.locked),
    accounts: deps.accounts,
    overlay: deps.overlay,
    setOverlay: deps.setOverlay,
    openPrefilledCompose: deps.openPrefilledCompose,
    pushToast: deps.pushToast,
  });

  const onOpenExternalFile = useCallback(
    (fileName: string) => {
      deps.setScreen("mail");
      deps.pushToast({
        tone: "info",
        title: t("toasts.externalFileReceived", { name: fileName }),
        detail: t("toasts.externalFileReadonlyDetail"),
      });
    },
    [deps],
  );

  const onBootstrapReady = useCallback(() => setBootstrapReady(true), []);
  useDesktopBootstrap({
    ...deps,
    setStorage: storageOps.setStorage,
    onTrayCompose: mailtoQueue.enqueue,
    onOpenExternalFile,
    onBootstrapReady,
  });

  const syncLabelForAccounts = useCallback(
    (next: EmailAccount[], activeNow: boolean, lang: LanguageCode) => {
      if (activeNow) {
        if (!isSyncLabelActive(runtimeRef.current.syncLabel)) {
          const nextLabel = t("topbar.syncingEllipsis");
          runtimeRef.current.syncLabel = nextLabel;
          deps.setSyncLabel(nextLabel);
        }
        return;
      }
      if (
        next.length > 0 &&
        deriveAccountSyncState(next).syncingAccounts.length === 0 &&
        !runtimeRef.current.manualSyncPending
      ) {
        const idle = resolveIdleSyncLabel(next, lang);
        runtimeRef.current.syncLabel = idle;
        deps.setSyncLabel(idle);
      }
    },
    [deps],
  );

  const mailDelta = useMailDeltaCoalescer(
    (mergedIds, historyByAccount, meta) => {
      deps.onMailDelta(mergedIds, historyByAccount, meta);
      void deps.refreshAccountsOnly().catch(() => undefined);
    },
    250,
  );

  useDesktopRuntimeEvents({
    onTrayCompose: mailtoQueue.enqueue,
    onTraySyncAll: deps.onTraySyncAll,
    onOpenExternalFile,
    onOpenNotification: deps.onOpenNotification,
    onProfileSwitched: () => {
      deps.dismissSendWindow?.();
      mailDelta.reset();
      setSyncProgressByAccount(new Map());
      setProfileHydrating(true);
      deps.onResetStoresForSwitch();
      void deps
        .refreshProfilesAndAccounts()
        .then((profile) => {
          if (!profile.requiresUnlock)
            deps.onNotificationProfileReady(profile.activeProfileId);
        })
        .catch(() => undefined)
        .finally(() => setProfileHydrating(false));
    },
    onAccountStatus: (p: AccountStatusEvent) => {
      const lang = getCurrentLanguage();
      const next = applyAccountStatusToList(
        runtimeRef.current.accounts,
        p,
        lang,
      );
      runtimeRef.current.accounts = next;
      deps.updateAccount(p.accountId, buildAccountStatusPatch(p, lang));
      const syncing = normalizeAccountRuntimeStatus(p.status) === "syncing";
      if (syncing) {
        setSyncProgressByAccount((prev) =>
          seedAccountSyncingProgress(
            prev,
            p.accountId,
            t("topbar.syncingEllipsis"),
          ),
        );
      }
      if (p.status) syncLabelForAccounts(next, syncing, lang);
    },
    onSyncProgress: (p: LiveSyncProgress) => {
      const lang = getCurrentLanguage();
      setSyncProgressByAccount((prev) => upsertLiveSyncProgress(prev, p));
      const cur = runtimeRef.current.accounts;
      const prevAcc = cur.find((a) => a.id === p.accountId);
      const next = applySyncProgressToAccounts(cur, p, lang);
      runtimeRef.current.accounts = next;
      const updatedAcc = next.find((a) => a.id === p.accountId);
      if (updatedAcc && updatedAcc !== prevAcc)
        deps.updateAccount(p.accountId, updatedAcc);
      syncLabelForAccounts(next, p.status === "syncing", lang);
      if (p.status !== "syncing" && prevAcc?.status === "syncing")
        void deps.refreshAccountsOnly().catch(() => undefined);
    },
    onFullSyncProgress: deps.onFullSyncProgress,
    onMailImportProgress: deps.onMailImportProgress,
    onMailDelta: mailDelta.push,
    onOutboxUpdated: (p) => {
      const pending = p.state === "undo_pending" && p.notBeforeAt > Date.now();
      if (p.jobId && !pending) deps.dismissSendWindow?.(p.jobId);
      mailDelta.push();
      if (p.state === "sent")
        deps.pushToast({ tone: "success", title: t("toasts.mailDelivered") });
      else if (p.state === "failed")
        deps.pushToast({
          tone: "danger",
          title: t("toasts.mailSendFailedOutbox"),
          detail: p.lastError,
        });
    },
    onTraySwitchProfile: (profileId) => void switchTrayProfile(profileId, deps),
  });

  return {
    ...storageOps,
    bootstrapReady,
    profileHydrating,
    syncProgressByAccount,
    onOpenNotification: deps.onOpenNotification,
  };
}
