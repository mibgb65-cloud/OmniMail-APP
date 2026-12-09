import { useCallback, useRef } from "react";
import { getCurrentLanguage, t } from "../i18n";
import { accountApi, parseBackendError } from "../services/backendClient";
import type { MailAiAction } from "../types/mailAi";
import {
  buildAccountStatusPatch,
  canTriggerManualSync,
  deriveAccountSyncState,
  resolveIdleSyncLabel,
} from "./accountSyncState";
import type { useAiStore } from "./useAiStore";
import type { useMailStore } from "./useMailStore";
import type { useToasts } from "./useToasts";
import type { useWorkspaceStore } from "./useWorkspaceStore";

export function useAppActions(
  workspace: ReturnType<typeof useWorkspaceStore>,
  mailStore: ReturnType<typeof useMailStore>,
  aiStore: ReturnType<typeof useAiStore>,
  toastStore: ReturnType<typeof useToasts>,
) {
  const { refreshUnreadView } = mailStore;
  const syncGuardRef = useRef(false);

  const triggerSyncAll = useCallback(() => {
    if (
      syncGuardRef.current ||
      !canTriggerManualSync(workspace.accounts, workspace.manualSyncPending)
    ) {
      return;
    }
    syncGuardRef.current = true;
    const count = workspace.accounts.length;
    workspace.beginManualSync();
    workspace.setSyncLabel(t("topbar.syncingAccounts", { count }));
    const minSpin = new Promise((r) => window.setTimeout(r, 420));

    void Promise.all([
      accountApi.triggerSync("").then(() => workspace.refreshAccountsOnly()),
      minSpin,
    ])
      .then(([accs]) => {
        refreshUnreadView();
        if (deriveAccountSyncState(accs).syncingAccounts.length === 0) {
          workspace.setSyncLabel(
            resolveIdleSyncLabel(accs, getCurrentLanguage()),
          );
          toastStore.pushToast({
            tone: "success",
            title: t("toasts.syncAllDone", { count }),
          });
        }
      })
      .catch((err) => {
        workspace.setSyncLabel(t("topbar.syncPartialFailed"));
        toastStore.pushToast({
          tone: "warning",
          title: t("toasts.syncProblem"),
          detail: parseBackendError(err).message,
        });
      })
      .finally(() => {
        syncGuardRef.current = false;
        workspace.endManualSync();
      });
  }, [workspace, toastStore, refreshUnreadView]);

  const triggerSyncAccount = useCallback(
    (accountId: string) => {
      if (!accountId) return;
      workspace.beginManualSync();
      workspace.updateAccount(accountId, { status: "syncing" });
      workspace.setSyncLabel(t("topbar.syncingEllipsis"));

      void accountApi
        .triggerSync(accountId)
        .then(() => workspace.refreshAccountsOnly())
        .then((accs) => {
          refreshUnreadView();
          if (deriveAccountSyncState(accs).syncingAccounts.length === 0) {
            workspace.setSyncLabel(
              resolveIdleSyncLabel(accs, getCurrentLanguage()),
            );
          }
        })
        .catch((err) => {
          const errMsg = parseBackendError(err).message;
          workspace.updateAccount(
            accountId,
            buildAccountStatusPatch(
              { accountId, status: "error", lastError: errMsg },
              getCurrentLanguage(),
            ),
          );
          void workspace.refreshAccountsOnly().catch(() => undefined);
          toastStore.pushToast({
            tone: "warning",
            title: t("toasts.syncProblem"),
            detail: errMsg,
          });
        })
        .finally(() => {
          workspace.endManualSync();
        });
    },
    [workspace, toastStore, refreshUnreadView],
  );

  const requestAiAction = useCallback(
    (actionLabel: string, action: MailAiAction) => {
      const cur = mailStore.selectedMail;
      if (
        !cur ||
        !workspace.settings.aiEnabled ||
        aiStore.result.status === "processing"
      ) {
        return;
      }
      workspace.setLeftNavOpen(false);
      aiStore.setAiOpen(true);
      if (aiStore.isSensitiveBlocked(cur)) {
        return;
      }
      if (workspace.settings.aiRequireConfirmEachTime) {
        workspace.setOverlay({
          type: "ai-consent",
          actionLabel,
          action,
          mailId: cur.id,
          profileId: workspace.activeProfileId,
        });
      } else {
        aiStore.runAction(cur.id, action, false);
      }
    },
    [mailStore.selectedMail, workspace, aiStore],
  );

  return { triggerSyncAll, triggerSyncAccount, requestAiAction };
}
