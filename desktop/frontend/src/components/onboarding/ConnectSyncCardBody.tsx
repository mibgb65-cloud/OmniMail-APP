import { useI18n } from "../../i18n";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";
import { Icon } from "../common/Icon";
import { needsProxyAction } from "./ProxyProbeActions";

export function ConnectSyncCardBody({
  task,
  stepIdx,
  stepHint,
  hasSyncTotal,
  syncPct,
  onExpandFailed,
  onConfigureProxy,
  onRetrySync,
  onViewDetails,
}: {
  task: AccountConnectTask;
  stepIdx: number;
  stepHint: string;
  hasSyncTotal: boolean;
  syncPct: number;
  onExpandFailed: (id: string) => void;
  onConfigureProxy?: () => void;
  onRetrySync: (id: string) => void;
  onViewDetails: (accountId: string) => void;
}) {
  const { t, localizeText } = useI18n();

  if (task.phase === "testing") {
    const isOAuth = task.source === "oauth";
    return (
      <>
        <div className="csd-step-track" aria-hidden="true">
          {[0, 1, 2, 3].map((idx) => (
            <span
              key={idx}
              className="csd-step-seg"
              data-state={
                idx < stepIdx ? "done" : idx === stepIdx ? "active" : "pending"
              }
            />
          ))}
        </div>
        <div className="csd-meta-row">
          <span className="truncate">{stepHint}</span>
          <span
            className="csd-meta-tag"
            data-tone={isOAuth ? "accent" : undefined}
          >
            {isOAuth
              ? t("onboarding.connectDockOAuthAutoShrunkTag")
              : t("onboarding.connectDockBgBadge")}
          </span>
        </div>
      </>
    );
  }

  if (task.phase === "syncing") {
    const soonHint =
      task.source === "workbuddy"
        ? t("onboarding.connectDockAgentSyncingHint")
        : task.source === "muse"
          ? t("onboarding.connectDockMuseSyncingHint")
          : t("onboarding.connectDockSyncingSoonHint");
    const encLabel =
      task.source === "muse"
        ? t("onboarding.connectDockMuseEncryptedHint")
        : t("onboarding.connectDockEncryptedHint");
    return (
      <>
        <div className="csd-progress-track" aria-hidden="true">
          {hasSyncTotal ? (
            <div
              className="csd-progress-fill"
              style={{ width: `${syncPct}%` }}
            />
          ) : (
            <div className="csd-progress-shimmer" />
          )}
        </div>
        <div className="csd-meta-row">
          <span className="truncate">
            {hasSyncTotal
              ? t("onboarding.connectDockSyncProcessed", {
                  current: task.syncCurrent,
                  total: task.syncTotal,
                })
              : soonHint}
          </span>
          <span className="csd-encrypted-tag">
            <Icon name="shield" size={12} />
            <span>{encLabel}</span>
          </span>
        </div>
      </>
    );
  }

  if (task.phase === "done") {
    return (
      <div className="csd-countdown-track" aria-hidden="true">
        <div
          className="csd-countdown-bar"
          data-paused={task.pausedAutoDismiss ? "true" : "false"}
        />
      </div>
    );
  }

  if (task.phase === "connect-failed") {
    const isDiagSource = task.source === "oauth" || task.source === "muse";
    const savedHint =
      task.source === "oauth" && task.report
        ? t("onboarding.connectDockOAuthFailedSavedHint")
        : isDiagSource || task.source === "workbuddy"
          ? t("onboarding.connectDockAgentFailedSavedHint")
          : t("onboarding.connectDockFailedSavedHint");
    return (
      <>
        <div className="csd-reason-box" data-tone="danger">
          {task.errorMessage
            ? localizeText(task.errorMessage)
            : t("onboarding.connectDockFailedFallback")}
        </div>
        <div className="csd-action-row">
          <span className="csd-action-hint" data-tone="danger">
            {savedHint}
          </span>
          <div className="csd-btn-group">
            {onConfigureProxy && needsProxyAction(task.report) && (
              <button
                type="button"
                className="csd-btn csd-btn-secondary"
                onClick={(e) => {
                  e.stopPropagation();
                  onConfigureProxy();
                }}
              >
                {t("networkProxy.configure")}
              </button>
            )}
            <button
              type="button"
              className="csd-btn csd-btn-danger"
              onClick={(e) => {
                e.stopPropagation();
                onExpandFailed(task.id);
              }}
            >
              {isDiagSource
                ? t("onboarding.connectDockExpandDiagnoseBtn")
                : t("onboarding.connectDockExpandEditBtn")}
            </button>
          </div>
        </div>
      </>
    );
  }

  const canOpenDiag =
    Boolean(task.accountId) &&
    task.source !== "workbuddy" &&
    task.source !== "muse";

  return (
    <>
      <div className="csd-reason-box" data-tone="warning">
        {task.errorMessage
          ? localizeText(task.errorMessage)
          : t("onboarding.connectDockIssueFallback")}
      </div>
      <div className="csd-action-row">
        <span className="csd-action-hint" data-tone="warning">
          {t("onboarding.connectDockIssueNoPwdHint")}
        </span>
        <div className="csd-btn-group">
          {canOpenDiag && (
            <button
              type="button"
              className="csd-btn csd-btn-secondary"
              onClick={() => task.accountId && onViewDetails(task.accountId)}
            >
              {t("onboarding.connectDockViewDetailsBtn")}
            </button>
          )}
          <button
            type="button"
            className="csd-btn csd-btn-primary"
            onClick={() => onRetrySync(task.id)}
          >
            {t("onboarding.connectDockRetrySyncBtn")}
          </button>
        </div>
      </div>
    </>
  );
}
