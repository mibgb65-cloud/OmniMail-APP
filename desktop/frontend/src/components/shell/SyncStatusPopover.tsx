import { useRef, type RefObject } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { deriveAccountSyncState } from "../../state/accountSyncState";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { FullSyncPopoverSection } from "./FullSyncPopoverSection";
import { SyncIssueAccountCard } from "./SyncIssueAccountCard";
import { JmapSyncAccountRow } from "./JmapSyncAccountRow";
import { SyncingAccountRows } from "./SyncingAccountRows";
import { useSyncPopoverOverlay } from "./useSyncPopoverOverlay";

export interface SyncStatusPopoverProps {
  open: boolean;
  anchorRef: RefObject<HTMLElement | null>;
  onClose: () => void;
}

export function SyncStatusPopover({
  open,
  anchorRef,
  onClose,
}: SyncStatusPopoverProps) {
  const { workspace, desktopBridge, triggerSyncAll } = useApp();
  const { lang, t, formatTime, localizeText } = useI18n();
  const popRef = useRef<HTMLDivElement | null>(null);
  const coords = useSyncPopoverOverlay(open, anchorRef, popRef, onClose);

  if (!open || typeof document === "undefined") return null;

  const {
    issueAccounts,
    healthyAccounts,
    authExpiredAccounts,
    syncingAccounts,
  } = deriveAccountSyncState(workspace.accounts);
  const issueCount = issueAccounts.length;
  const syncingCount = syncingAccounts.length;
  const jmapAccounts = workspace.accounts.filter(
    (account) =>
      account.protocol === "jmap" &&
      (account.status === "connected" || account.status === "syncing"),
  );
  const badgeTone =
    authExpiredAccounts.length > 0
      ? "danger"
      : issueCount > 0
        ? "warning"
        : syncingCount > 0
          ? "syncing"
          : "healthy";
  const sampleNames = healthyAccounts
    .slice(0, 3)
    .map((a) => localizeText(a.providerLabel || a.name))
    .filter(Boolean)
    .join(lang === "en-US" ? ", " : "、");

  return createPortal(
    <div
      ref={popRef}
      role="dialog"
      aria-label={t("topbar.popTitle")}
      className="sync-status-popover"
      style={{ top: coords.top, left: coords.left, width: coords.width }}
    >
      <div className="ssp-head">
        <div className="ssp-head-left">
          <div className="ssp-title-row">
            <span className="ssp-title">{t("topbar.popTitle")}</span>
            <span className="ssp-badge" data-tone={badgeTone}>
              {issueCount > 0
                ? t("topbar.popIssueBadge", { count: issueCount })
                : syncingCount > 0
                  ? t("topbar.popSyncingBadge", { count: syncingCount })
                  : t("topbar.popHealthyBadge")}
            </span>
          </div>
          <span className="ssp-subtitle">{t("topbar.popSubtitle")}</span>
        </div>
        <button
          type="button"
          className="ssp-retry-all-btn"
          onClick={() => triggerSyncAll()}
        >
          {issueCount > 0 ? t("topbar.popRetryAll") : t("topbar.popSyncAll")}
        </button>
      </div>

      {syncingCount > 0 && (
        <SyncingAccountRows
          accounts={syncingAccounts}
          progressMap={desktopBridge?.syncProgressByAccount}
          onClosePopover={onClose}
        />
      )}

      {issueCount > 0 ? (
        <FadeScroll className="ssp-card-list" style={{ maxHeight: 332 }}>
          {issueAccounts.map((acc) => (
            <SyncIssueAccountCard
              key={acc.id}
              account={acc}
              onClosePopover={onClose}
            />
          ))}
        </FadeScroll>
      ) : syncingCount === 0 ? (
        <div className="ssp-all-healthy-card">
          <div className="ssp-healthy-title-row">
            <Icon name="checkCircle" size={16} />
            <strong>{t("topbar.popAllHealthyTitle")}</strong>
          </div>
          <p className="ssp-healthy-desc">
            {t("topbar.popAllHealthySub", { count: workspace.accounts.length })}
          </p>
        </div>
      ) : null}

      {jmapAccounts.length > 0 && (
        <FadeScroll className="ssp-card-list" style={{ maxHeight: 160 }}>
          {jmapAccounts.map((account) => (
            <JmapSyncAccountRow key={account.id} account={account} showName />
          ))}
        </FadeScroll>
      )}
      <FullSyncPopoverSection />
      {issueCount > 0 && healthyAccounts.length > 0 && (
        <div className="ssp-healthy-summary">
          <span className="ssp-healthy-left truncate">
            <span className="ssp-healthy-dot" aria-hidden="true" />
            <span className="truncate">
              {sampleNames
                ? t("topbar.popHealthyOthersWithSample", {
                    count: healthyAccounts.length,
                    sample: sampleNames,
                  })
                : t("topbar.popHealthyOthers", {
                    count: healthyAccounts.length,
                  })}
            </span>
          </span>
          <span className="ssp-healthy-time">
            {formatTime(healthyAccounts[0].lastSyncedAt)}
          </span>
        </div>
      )}
    </div>,
    document.body,
  );
}
