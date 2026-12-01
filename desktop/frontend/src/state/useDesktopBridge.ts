import { useCallback, useEffect, useMemo, useRef, useState } from "react";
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
import { useDesktopBootstrap } from "./useDesktopBootstrap";
import { useDesktopStorageOps } from "./useDesktopStorageOps";

export function useDesktopBridge(deps: DesktopBridgeDeps) {
  const storageOps = useDesktopStorageOps(
    deps.settings,
    deps.refreshProfilesAndAccounts,
    deps.onNotificationReady,
  );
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

  const onTrayCompose = useCallback(
    (to?: string[], subject?: string, body?: string) => {
      deps.setScreen("mail");
      deps.openNewCompose(to);
      if (subject || body) {
        deps.updateComposeDraft({
          ...(subject ? { subject } : {}),
          ...(body ? { body } : {}),
        });
      }
    },
    [deps],
  );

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

  useDesktopBootstrap({
    ...deps,
    setStorage: storageOps.setStorage,
    onTrayCompose,
    onOpenExternalFile,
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

  const coalescedMailDelta = useMailDeltaCoalescer((mergedIds) => {
    deps.onMailDelta(mergedIds);
    void deps.refreshAccountsOnly().catch(() => undefined);
  }, 250);

  const eventHandlers = useMemo(
    () => ({
      onTrayCompose,
      onTraySyncAll: deps.onTraySyncAll,
      onOpenExternalFile,
      onOpenNotification: deps.onOpenNotification,
      onProfileSwitched: () => {
        setSyncProgressByAccount(new Map());
        deps.onResetStoresForSwitch();
        void deps
          .refreshProfilesAndAccounts()
          .then((profile) => {
            if (!profile.requiresUnlock)
              deps.onNotificationProfileReady(profile.activeProfileId);
          })
          .catch(() => undefined);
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
        if (normalizeAccountRuntimeStatus(p.status) === "syncing") {
          setSyncProgressByAccount((prev) =>
            seedAccountSyncingProgress(
              prev,
              p.accountId,
              t("topbar.syncingEllipsis"),
            ),
          );
        }
        if (p.status)
          syncLabelForAccounts(
            next,
            normalizeAccountRuntimeStatus(p.status) === "syncing",
            lang,
          );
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
      onMailDelta: coalescedMailDelta,
      onOutboxUpdated: (p: { state: string; lastError?: string }) => {
        coalescedMailDelta();
        if (p.state === "sent")
          deps.pushToast({ tone: "success", title: t("toasts.mailDelivered") });
        else if (p.state === "failed")
          deps.pushToast({
            tone: "danger",
            title: t("toasts.mailSendFailedOutbox"),
            detail: p.lastError,
          });
      },
      onTrayUnlockProfile: (profileId: string) =>
        deps.setOverlay({
          type: "profile-manage",
          mode: "unlock",
          targetProfileId: profileId,
        }),
    }),
    [
      coalescedMailDelta,
      deps,
      onOpenExternalFile,
      onTrayCompose,
      syncLabelForAccounts,
    ],
  );
  useDesktopRuntimeEvents(eventHandlers);

  return {
    ...storageOps,
    syncProgressByAccount,
    onOpenNotification: deps.onOpenNotification,
  };
}
