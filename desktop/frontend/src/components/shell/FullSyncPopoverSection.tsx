import { DownloadProgress } from "../common/DownloadProgress";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import {
  calcFullSyncPercent,
  formatFullSyncStatusText,
} from "../../utils/fullSyncDisplay";
import { ProviderIcon } from "../common/ProviderIcon";

export function FullSyncPopoverSection() {
  const { workspace, fullSyncStore } = useApp();
  const { lang, t } = useI18n();

  const byAccount = fullSyncStore?.byAccount;
  const activeItems = workspace.accounts
    .map((account) => ({
      account,
      state: byAccount?.get(account.id),
    }))
    .filter(({ state }) => {
      const s = state?.state;
      return (
        s === "running" ||
        s === "paused" ||
        s === "error" ||
        Boolean(state?.pendingBodies)
      );
    });

  if (activeItems.length === 0) return null;

  return (
    <div className="ssp-full-sync-section">
      <div className="ssp-full-sync-head">
        <span>{t("fullSync.popoverSectionTitle")}</span>
      </div>
      <div className="ssp-full-sync-list">
        {activeItems.map(({ account, state }) => {
          const isRunning = state?.state === "running";
          const pct = calcFullSyncPercent(state);
          return (
            <div key={account.id} className="ssp-full-sync-row">
              <div className="ssp-full-sync-top">
                <span className="ssp-full-sync-account truncate">
                  <ProviderIcon provider={account.provider} size={15} />
                  <span className="truncate">
                    {resolveSidebarAccountTitle(account, lang)}
                  </span>
                </span>
                {state?.state !== "completed" && state?.state !== "idle" && (
                  <Button
                    variant="plain"
                    className="ssp-full-sync-action"
                    onClick={() =>
                      void (isRunning
                        ? fullSyncStore.pauseFullSync(account.id)
                        : fullSyncStore.startFullSync(
                            account.id,
                            Boolean(state?.includeJunk),
                          ))
                    }
                  >
                    {isRunning
                      ? t("fullSync.pauseBtn")
                      : state?.state === "error"
                        ? t("common.retry")
                        : t("fullSync.resumeBtn")}
                  </Button>
                )}
              </div>
              <div className="ssp-full-sync-sub" data-state={state?.state}>
                {formatFullSyncStatusText(state, t)}
              </div>
              <DownloadProgress scope="full" accountId={account.id} />
              <DownloadProgress scope="retry" accountId={account.id} />
              <div className="full-sync-progress-track" aria-hidden="true">
                <div
                  className="full-sync-progress-fill"
                  data-state={state?.state ?? "idle"}
                  style={{ width: `${pct}%` }}
                />
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
