import { DownloadProgress } from "../common/DownloadProgress";
import { Button } from "../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import {
  accountApi,
  diagnosticApi,
  parseBackendError,
} from "../../services/backendClient";
import { useDownloads } from "../../state/transferProgress";
import { useApp } from "../../state/AppContext";
import type { LiveSyncProgress } from "../../state/syncProgress";
import type { EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { AsyncStateGlyph } from "../common/AsyncStateGlyph";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";

const SLOW_SYNC_THRESHOLD_SEC = 15;

export interface SyncingAccountRowsProps {
  accounts: readonly EmailAccount[];
  progressMap?: ReadonlyMap<string, LiveSyncProgress>;
  onClosePopover: () => void;
}

export function SyncingAccountRows({
  accounts,
  progressMap,
  onClosePopover,
}: SyncingAccountRowsProps) {
  const { workspace, toastStore } = useApp();
  const { lang, t, localizeText } = useI18n();
  const [nowMs, setNowMs] = useState(() => Date.now());
  const [exporting, setExporting] = useState(false);

  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, []);

  const handleReconnect = async (accountId: string) => {
    try {
      await accountApi.reconnectSync(accountId);
      toastStore.pushToast({
        tone: "info",
        title: t("topbar.popReconnectTriggered"),
      });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    }
  };

  const handleExportDiag = async () => {
    if (exporting) return;
    setExporting(true);
    try {
      const saved = await diagnosticApi.exportDiagnosticBundle();
      if (!saved) return;
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.exportedDiagBundle"),
        detail: saved,
      });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("toasts.exportDiagBundleFailed"),
        detail: parseBackendError(err).message,
      });
    } finally {
      setExporting(false);
    }
  };

  const transfers = useDownloads();
  const recentDownload = (accountId: string) =>
    transfers.some(
      (d) =>
        d.accountId === accountId &&
        d.scope === "sync" &&
        (nowMs - d.lastActivity) / 1000 < SLOW_SYNC_THRESHOLD_SEC,
    );
  const hasSlowAccount = accounts.some((acc) => {
    const startedAt = progressMap?.get(acc.id)?.startedAt ?? 0;
    return (
      !recentDownload(acc.id) &&
      startedAt > 0 &&
      Math.floor((nowMs - startedAt) / 1000) >= SLOW_SYNC_THRESHOLD_SEC
    );
  });

  return (
    <div className="ssp-syncing-section">
      <FadeScroll
        surface="--bg-popover"
        className="ssp-card-list"
        style={{ maxHeight: 240 }}
      >
        {accounts.map((acc) => {
          const prog = progressMap?.get(acc.id);
          const startedAt = prog?.startedAt ?? 0;
          const elapsedSec =
            startedAt > 0
              ? Math.max(0, Math.floor((nowMs - startedAt) / 1000))
              : 0;
          const isSlow =
            !recentDownload(acc.id) && elapsedSec >= SLOW_SYNC_THRESHOLD_SEC;
          const stageLabel = prog?.stage
            ? localizeText(prog.stage)
            : t("topbar.popSyncingStageFallback");
          const countPart =
            prog && prog.total > 0 ? ` (${prog.current}/${prog.total})` : "";
          const boxPart =
            prog?.mailbox && !stageLabel.includes(prog.mailbox)
              ? ` · ${prog.mailbox}`
              : "";

          return (
            <div
              key={acc.id}
              className={`ssp-syncing-row${isSlow ? " is-slow" : ""}`}
            >
              <div className="ssp-syncing-top">
                <span className="ssp-syncing-title truncate">
                  <AsyncStateGlyph status="loading" size={13} />
                  <span className="truncate">
                    {resolveSidebarAccountTitle(acc, lang)}
                  </span>
                </span>
                <span className="ssp-syncing-elapsed">
                  {t("topbar.popElapsedSeconds", { seconds: elapsedSec })}
                </span>
              </div>
              <div className="ssp-syncing-stage truncate">
                {`${stageLabel}${boxPart}${countPart}`}
              </div>
              <DownloadProgress scope="sync" accountId={acc.id} />
              <div className="ssp-syncing-actions">
                <Button
                  variant="plain"
                  className="ssp-btn-secondary"
                  onClick={() => void handleReconnect(acc.id)}
                >
                  {t("topbar.popReconnectSync")}
                </Button>
                <Button
                  variant="plain"
                  className="ssp-btn-secondary"
                  onClick={() => {
                    onClosePopover();
                    workspace.setOverlay({
                      type: "diagnostics",
                      accountId: acc.id,
                    });
                  }}
                >
                  {t("topbar.popOpenDiagLogs")}
                </Button>
              </div>
            </div>
          );
        })}
      </FadeScroll>

      {hasSlowAccount && (
        <div className="ssp-slow-sync-banner">
          <span className="ssp-slow-sync-text">
            {t("topbar.popSlowSyncHint")}
          </span>
          <div className="ssp-syncing-actions">
            <Button
              variant="plain"
              className="ssp-btn-secondary"
              onClick={() => void handleReconnect("")}
            >
              {t("topbar.popReconnectSync")}
            </Button>
            <Button
              variant="plain"
              className="ssp-btn-secondary"
              disabled={exporting}
              onClick={() => void handleExportDiag()}
            >
              {t("topbar.popExportDiagBundle")}
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
