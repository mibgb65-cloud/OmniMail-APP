import { Button } from "../ui/button";
import { useRef, type RefObject } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { deriveAccountSyncState } from "../../state/accountSyncState";
import { useApp } from "../../state/AppContext";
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
  const { t } = useI18n();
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
          : "connected";

  return createPortal(
    <div
      ref={popRef}
      role="dialog"
      aria-label={t("topbar.popTitle")}
      className="sync-status-popover"
      style={{
        top: coords.top,
        left: coords.left,
        width: coords.width,
        maxHeight: `calc(100vh - ${coords.top + 12}px)`,
      }}
    >
      <div className="ssp-head">
        <div className="ssp-title-row">
          <span className="ssp-title">{t("topbar.popTitle")}</span>
          <span className="ssp-badge" data-tone={badgeTone}>
            {issueCount > 0
              ? t("topbar.popIssueBadge", { count: issueCount })
              : syncingCount > 0
                ? t("topbar.popSyncingBadge", { count: syncingCount })
                : t("topbar.popConnectedBadge", {
                    count: healthyAccounts.length,
                  })}
          </span>
        </div>
        <Button
          variant="plain"
          className="ssp-retry-all-btn"
          onClick={() => triggerSyncAll()}
        >
          {issueCount > 0 ? t("topbar.popRetryAll") : t("topbar.popSyncAll")}
        </Button>
      </div>

      {syncingCount > 0 && (
        <SyncingAccountRows
          accounts={syncingAccounts}
          progressMap={desktopBridge?.syncProgressByAccount}
          onClosePopover={onClose}
        />
      )}

      {issueCount > 0 && (
        <FadeScroll
          surface="--bg-popover"
          className="ssp-card-list"
          style={{ maxHeight: 332 }}
        >
          {issueAccounts.map((acc) => (
            <SyncIssueAccountCard
              key={acc.id}
              account={acc}
              onClosePopover={onClose}
            />
          ))}
        </FadeScroll>
      )}

      {jmapAccounts.length > 0 && (
        <FadeScroll
          surface="--bg-popover"
          className="ssp-card-list"
          style={{ maxHeight: 160 }}
        >
          {jmapAccounts.map((account) => (
            <JmapSyncAccountRow key={account.id} account={account} showName />
          ))}
        </FadeScroll>
      )}
      <FullSyncPopoverSection />
    </div>,
    document.body,
  );
}
