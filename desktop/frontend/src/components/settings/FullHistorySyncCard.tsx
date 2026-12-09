import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import {
  calcFullSyncPercent,
  formatFullSyncStatusText,
} from "../../utils/fullSyncDisplay";
import { Checkbox } from "../common/Checkbox";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";

export function FullHistorySyncCard({ accountId }: { accountId?: string }) {
  const { workspace, fullSyncStore } = useApp();
  const { lang, t } = useI18n();
  const [includeJunk, setIncludeJunk] = useState(false);

  const accounts = accountId
    ? workspace.accounts.filter((a) => a.id === accountId)
    : workspace.accounts;
  if (accounts.length === 0) return null;

  const anyRunning = accounts.some(
    (a) => fullSyncStore.byAccount.get(a.id)?.state === "running",
  );
  const anyPaused = accounts.some((a) => {
    const st = fullSyncStore.byAccount.get(a.id)?.state;
    return st === "paused" || st === "error";
  });
  const hasDomesticProvider = accounts.some(
    (a) => a.provider === "qq" || a.provider === "netease",
  );

  return (
    <div className="settings-card full-sync-card">
      <div className="row-between" style={{ gap: 12, flexWrap: "wrap" }}>
        <div>
          <strong style={{ fontSize: 14 }}>
            {accountId
              ? t("fullSync.accountCardTitle")
              : t("fullSync.cardTitle")}
          </strong>
          <div className="text-xs text-muted" style={{ marginTop: 3 }}>
            {accountId ? t("fullSync.accountCardDesc") : t("fullSync.cardDesc")}
          </div>
        </div>
        {!accountId && (
          <div className="row" style={{ gap: 8, flexShrink: 0 }}>
            {anyRunning ? (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => void fullSyncStore.pauseFullSync("")}
              >
                {t("fullSync.pauseAllBtn")}
              </button>
            ) : (
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() =>
                  void fullSyncStore.startFullSync("", includeJunk)
                }
              >
                <Icon name="download" size={13} />{" "}
                {anyPaused
                  ? t("fullSync.resumeAllBtn")
                  : t("fullSync.startAllBtn")}
              </button>
            )}
          </div>
        )}
      </div>

      <div className="full-sync-junk-toggle">
        <Checkbox checked={includeJunk} onChange={setIncludeJunk} size="sm">
          {t("fullSync.includeJunkLabel")}
        </Checkbox>
      </div>

      <div className="full-sync-account-list">
        {accounts.map((acc) => {
          const st = fullSyncStore.byAccount.get(acc.id);
          const status = st?.state ?? "idle";
          const pct = calcFullSyncPercent(st);
          const title = resolveSidebarAccountTitle(acc, lang);
          return (
            <div key={acc.id} className="full-sync-account-row">
              <div className="full-sync-account-meta">
                <ProviderIcon provider={acc.provider} size={20} />
                <div className="truncate">
                  <div className="full-sync-account-name truncate">{title}</div>
                  <div
                    className="full-sync-account-sub truncate"
                    data-state={status}
                  >
                    {formatFullSyncStatusText(st, t)}
                  </div>
                </div>
              </div>
              <div className="full-sync-account-actions">
                {status === "running" ? (
                  <>
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      onClick={() => void fullSyncStore.pauseFullSync(acc.id)}
                    >
                      {t("fullSync.pauseBtn")}
                    </button>
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      onClick={() => void fullSyncStore.cancelFullSync(acc.id)}
                    >
                      {t("fullSync.cancelBtn")}
                    </button>
                  </>
                ) : (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() =>
                      void fullSyncStore.startFullSync(acc.id, includeJunk)
                    }
                  >
                    {status === "paused" || status === "error"
                      ? t("fullSync.resumeBtn")
                      : t("fullSync.startBtn")}
                  </button>
                )}
              </div>
              {(status === "running" ||
                status === "paused" ||
                status === "completed") && (
                <div className="full-sync-progress-track" aria-hidden="true">
                  <div
                    className="full-sync-progress-fill"
                    data-state={status}
                    style={{ width: `${pct}%` }}
                  />
                </div>
              )}
            </div>
          );
        })}
      </div>

      {hasDomesticProvider && (
        <div className="full-sync-provider-tip">
          <Icon name="info" size={14} />
          <span>{t("fullSync.providerRangeTip")}</span>
        </div>
      )}
    </div>
  );
}
