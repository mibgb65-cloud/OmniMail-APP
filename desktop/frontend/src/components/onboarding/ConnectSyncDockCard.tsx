import { Button } from "../ui/button";
import type { KeyboardEvent } from "react";
import { useI18n } from "../../i18n";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";
import { DownloadProgress } from "../common/DownloadProgress";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { ConnectSyncCardBody } from "./ConnectSyncCardBody";
import { resolveDockCardTexts } from "./connectSyncCardMeta";

export interface ConnectSyncDockCardProps {
  task: AccountConnectTask;
  onDismiss: (id: string) => void;
  onExpandFailed: (id: string) => void;
  onConfigureProxy?: () => void;
  onRetrySync: (id: string) => void;
  onViewDetails: (accountId: string) => void;
  onPauseDismiss: (id: string) => void;
  onResumeDismiss: (id: string) => void;
}

export function ConnectSyncDockCard(p: ConnectSyncDockCardProps) {
  const { t, localizeText } = useI18n();
  const { task } = p;
  const isFailed = task.phase === "connect-failed";
  const isDone = task.phase === "done";
  const stepIdx = Math.max(0, Math.min(3, task.handshakeStepIndex));
  const hasSyncTotal = task.syncTotal > 0;
  const syncPct = hasSyncTotal
    ? Math.min(100, Math.round((task.syncCurrent / task.syncTotal) * 100))
    : 0;

  const { title, subline, testingPill, failedPill, stepHint } =
    resolveDockCardTexts(t, localizeText, task, stepIdx);

  const handleCardKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    if (!isFailed || e.target !== e.currentTarget) return;
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      p.onExpandFailed(task.id);
    }
  };

  return (
    <article
      className="connect-sync-card"
      role={isFailed ? "alert" : "status"}
      aria-live={isFailed ? undefined : "polite"}
      data-phase={task.phase}
      data-exiting={task.exiting ? "true" : "false"}
      tabIndex={isFailed ? 0 : undefined}
      onClick={isFailed ? () => p.onExpandFailed(task.id) : undefined}
      onKeyDown={isFailed ? handleCardKeyDown : undefined}
      onMouseEnter={isDone ? () => p.onPauseDismiss(task.id) : undefined}
      onMouseLeave={isDone ? () => p.onResumeDismiss(task.id) : undefined}
    >
      <div className="csd-head">
        <div className="csd-ident">
          <span className="csd-icon-box" data-phase={task.phase}>
            {isDone ? (
              <Icon name="checkCircle" size={18} />
            ) : (
              <ProviderIcon provider={task.provider} size={18} />
            )}
          </span>
          <div className="csd-titles">
            <strong className="csd-title truncate">{title}</strong>
            <span className="csd-sub truncate">{subline}</span>
          </div>
        </div>
        <div className="csd-head-right">
          {task.phase === "testing" && (
            <span className="csd-pill" data-tone="accent">
              {testingPill}
            </span>
          )}
          {task.phase === "syncing" && (
            <span className="csd-pill" data-tone="accent">
              {hasSyncTotal
                ? `${syncPct}%`
                : t("onboarding.connectDockSyncingBadgeSoon")}
            </span>
          )}
          {isFailed && (
            <span className="csd-pill" data-tone="danger">
              {failedPill}
            </span>
          )}
          {task.phase === "sync-issue" && (
            <span className="csd-pill" data-tone="warning">
              {t("onboarding.connectDockIssueBadge")}
            </span>
          )}
          <Button
            variant="plain"
            className="csd-close-btn"
            aria-label={t("onboarding.connectDockCloseAria", {
              name: task.accountName,
            })}
            onClick={(e) => {
              e.stopPropagation();
              p.onDismiss(task.id);
            }}
          >
            <Icon name="x" size={14} />
          </Button>
        </div>
      </div>

      <ConnectSyncCardBody
        task={task}
        stepIdx={stepIdx}
        stepHint={stepHint}
        hasSyncTotal={hasSyncTotal}
        syncPct={syncPct}
        onExpandFailed={p.onExpandFailed}
        onConfigureProxy={p.onConfigureProxy}
        onRetrySync={p.onRetrySync}
        onViewDetails={p.onViewDetails}
      />
      {task.phase === "syncing" && task.accountId && (
        <DownloadProgress scope="sync" accountId={task.accountId} />
      )}
    </article>
  );
}
