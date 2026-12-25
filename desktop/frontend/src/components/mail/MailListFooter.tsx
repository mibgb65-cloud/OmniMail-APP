import { DownloadProgress } from "../common/DownloadProgress";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { resolveMailListFooterKind } from "../../state/mailListBackfillPolicy";

interface MailListFooterProps {
  accountId?: string | null;
  folder?: string;
  loadingMore: boolean;
  loadingRemoteOlder: boolean;
  loadMoreError: string;
  hasMore: boolean;
  hasRemoteMore: boolean;
  loadedCount: number;
  displayTotal: number;
  remoteTotalCount: number;
  canManualBackfill: boolean;
  backgroundHistorySyncing?: boolean;
  onRetry: () => void;
  onManualLoadOlder: () => void;
}

function FooterSpinner({ tone }: { tone: "neutral" | "accent" }) {
  return (
    <span
      className={`mail-list-footer-spinner is-${tone}`}
      aria-hidden="true"
    />
  );
}

function MailCardSkeleton({ variant }: { variant: 1 | 2 }) {
  return (
    <div
      className={`mail-card-skeleton mail-message-row is-v${variant}`}
      aria-hidden="true"
    >
      <span className="mail-card-skeleton-bar mail-skel-dot" />
      <span className="mail-card-skeleton-bar mail-card-avatar" />
      <div className="mail-card-content">
        <div className="mail-card-skeleton-row">
          <span className="mail-card-skeleton-bar sk-sender" />
          <span className="mail-card-skeleton-bar sk-time" />
        </div>
        <span className="mail-card-skeleton-bar sk-subject" />
        <span className="mail-card-skeleton-bar sk-snippet" />
      </div>
    </div>
  );
}

export function MailListFooter({
  accountId,
  folder,
  loadingMore,
  loadingRemoteOlder,
  loadMoreError,
  hasMore,
  hasRemoteMore,
  loadedCount,
  displayTotal,
  remoteTotalCount,
  canManualBackfill,
  backgroundHistorySyncing = false,
  onRetry,
  onManualLoadOlder,
}: MailListFooterProps) {
  const { t } = useI18n();
  const kind = resolveMailListFooterKind({
    loadingMore,
    loadingRemoteOlder,
    loadMoreError,
    hasMore,
    hasRemoteMore,
    loadedCount,
    canManualBackfill,
    backgroundHistorySyncing,
  });

  if (kind === "none") return null;

  if (kind === "local-loading") {
    return (
      <div className="mail-list-footer" role="status" aria-live="polite">
        <div className="mail-list-status-pill is-local">
          <FooterSpinner tone="neutral" />
          <span>{t("mailList.loadingMore")}</span>
        </div>
      </div>
    );
  }

  if (kind === "remote-loading") {
    const showProgress = remoteTotalCount > displayTotal && displayTotal > 0;
    return (
      <div className="mail-list-footer" role="status" aria-live="polite">
        <MailCardSkeleton variant={1} />
        <MailCardSkeleton variant={2} />
        <div className="mail-list-status-pill is-remote">
          <FooterSpinner tone="accent" />
          <span className="mail-list-status-text">
            {showProgress
              ? t("mailList.loadingRemoteOlderProgress", {
                  synced: displayTotal,
                  total: remoteTotalCount,
                })
              : t("mailList.loadingRemoteOlder")}
          </span>
          <DownloadProgress
            scope="older"
            accountId={accountId}
            folder={folder}
          />
        </div>
      </div>
    );
  }

  if (kind === "manual-more") {
    const remaining = Math.max(0, remoteTotalCount - displayTotal);
    return (
      <div className="mail-list-footer">
        <div className="mail-list-status-pill is-manual">
          <span className="mail-list-status-text">
            {remaining > 0
              ? t("mailList.remoteMoreAvailableCount", { remaining })
              : t("mailList.remoteMoreAvailable")}
          </span>
          <Button
            variant="plain"
            className="mail-list-footer-btn"
            onClick={onManualLoadOlder}
          >
            {t("mailList.loadOlderBtn")}
          </Button>
        </div>
      </div>
    );
  }

  if (kind === "error") {
    return (
      <div className="mail-list-footer" role="alert">
        <div className="mail-list-status-pill is-error">
          <span className="mail-list-status-text">
            {t("mailList.loadMoreFailed", { reason: loadMoreError })}
          </span>
          <Button
            variant="plain"
            className="mail-list-footer-btn is-error"
            onClick={onRetry}
          >
            {t("mailList.retryLoadMoreBtn")}
          </Button>
        </div>
      </div>
    );
  }

  if (kind === "background-syncing") {
    const shown = Math.max(loadedCount, displayTotal);
    return (
      <div className="mail-list-footer" role="status" aria-live="polite">
        <div className="mail-list-status-pill is-remote">
          <FooterSpinner tone="accent" />
          <span className="truncate">
            {t("mailList.backgroundHistorySyncing", { count: shown })}
          </span>
          <DownloadProgress
            scope="full"
            accountId={accountId}
            folder={folder}
          />
        </div>
      </div>
    );
  }

  const endTotal = Math.max(loadedCount, displayTotal);
  return (
    <div className="mail-list-footer">
      <div className="mail-list-end-line">
        <span className="mail-list-end-rule" aria-hidden="true" />
        <span className="mail-list-end-text">
          {t("mailList.allMailsLoaded", { count: endTotal })}
        </span>
        <span className="mail-list-end-rule" aria-hidden="true" />
      </div>
    </div>
  );
}
