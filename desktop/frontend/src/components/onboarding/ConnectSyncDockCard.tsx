import type { KeyboardEvent } from "react";
import { useI18n, type TranslationKey } from "../../i18n";
import type { AccountConnectTask } from "../../state/useAccountConnectStore";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { ConnectSyncCardBody } from "./ConnectSyncCardBody";

const STEP_META: ReadonlyArray<{
  shortKey: TranslationKey;
  hintKey: TranslationKey;
}> = [
  {
    shortKey: "onboarding.connectDockStep1Short",
    hintKey: "onboarding.connectDockStep1Hint",
  },
  {
    shortKey: "onboarding.connectDockStep2Short",
    hintKey: "onboarding.connectDockStep2Hint",
  },
  {
    shortKey: "onboarding.connectDockStep3Short",
    hintKey: "onboarding.connectDockStep3Hint",
  },
  {
    shortKey: "onboarding.connectDockStep4Short",
    hintKey: "onboarding.connectDockStep4Hint",
  },
];

export interface ConnectSyncDockCardProps {
  task: AccountConnectTask;
  onDismiss: (id: string) => void;
  onExpandFailed: (id: string) => void;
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
  const stepInfo = STEP_META[stepIdx];
  const hasSyncTotal = task.syncTotal > 0;
  const syncPct = hasSyncTotal
    ? Math.min(100, Math.round((task.syncCurrent / task.syncTotal) * 100))
    : 0;

  const handleCardKeyDown = (e: KeyboardEvent<HTMLElement>) => {
    if (!isFailed || e.target !== e.currentTarget) return;
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      p.onExpandFailed(task.id);
    }
  };

  const title =
    task.phase === "testing"
      ? t("onboarding.connectDockTestingTitle", { name: task.accountName })
      : task.phase === "syncing"
        ? task.stageText
          ? localizeText(task.stageText)
          : t("onboarding.connectDockSyncingTitle")
        : isDone
          ? t("onboarding.connectDockDoneTitle", { name: task.accountName })
          : isFailed
            ? t("onboarding.connectDockFailedTitle", { name: task.accountName })
            : t("onboarding.connectDockIssueTitle", { name: task.accountName });

  const subline =
    task.phase === "syncing"
      ? `${task.accountName} · ${task.email}`
      : isDone
        ? t("onboarding.connectDockDoneHoverHint")
        : task.email;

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
              {t(stepInfo.shortKey)}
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
              {t("onboarding.connectDockFailedBadge")}
            </span>
          )}
          {task.phase === "sync-issue" && (
            <span className="csd-pill" data-tone="warning">
              {t("onboarding.connectDockIssueBadge")}
            </span>
          )}
          <button
            type="button"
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
          </button>
        </div>
      </div>

      <ConnectSyncCardBody
        task={task}
        stepIdx={stepIdx}
        stepHint={t(stepInfo.hintKey)}
        hasSyncTotal={hasSyncTotal}
        syncPct={syncPct}
        onExpandFailed={p.onExpandFailed}
        onRetrySync={p.onRetrySync}
        onViewDetails={p.onViewDetails}
      />
    </article>
  );
}
