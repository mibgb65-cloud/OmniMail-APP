import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { LabelPickerPopover } from "./LabelPickerPopover";

export function MailListBatchBar() {
  const { t } = useI18n();
  const { workspace, mailStore, toastStore } = useApp();
  const { checkedIds } = mailStore;
  const [labelAnchor, setLabelAnchor] = useState<HTMLElement | null>(null);

  if (checkedIds.length === 0) return null;
  const pushInfo = (title: string) =>
    toastStore.pushToast({ tone: "info", title });

  return (
    <div className="batch-bar">
      <strong>
        {t("mailList.batchSelected", { count: checkedIds.length })}
      </strong>
      <Button
        variant="icon"
        onClick={mailStore.clearChecked}
        aria-label={t("mailList.batchClearAria")}
      >
        <Icon name="x" size={14} />
      </Button>
      <div className="batch-actions">
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            mailStore.markRead(checkedIds, false);
            pushInfo(t("toasts.markedReadCount", { count: checkedIds.length }));
          }}
        >
          {t("mailList.batchMarkRead")}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          data-batch-label-trigger="true"
          aria-expanded={labelAnchor !== null}
          className={labelAnchor ? "is-label-open" : undefined}
          onMouseDown={(e) => e.stopPropagation()}
          onClick={(e) => {
            const el = e.currentTarget;
            setLabelAnchor((prev) => (prev ? null : el));
          }}
        >
          {t("labels.batchLabel")}
        </Button>
        {labelAnchor && (
          <LabelPickerPopover
            mailIds={checkedIds}
            anchorEl={labelAnchor}
            onClose={() => setLabelAnchor(null)}
          />
        )}
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            mailStore.moveMails(checkedIds, "archive");
            pushInfo(t("toasts.batchArchived"));
          }}
        >
          {t("mailList.batchArchive")}
        </Button>
        <Button
          variant="secondary"
          size="sm"
          onClick={() =>
            workspace.setOverlay({ type: "move-folder", mailIds: checkedIds })
          }
        >
          {t("mailList.batchMove")}
        </Button>
        <Button
          variant="dangerSoft"
          size="sm"
          onClick={() => {
            mailStore.moveMails(checkedIds, "trash");
            pushInfo(t("toasts.batchMovedTrash"));
          }}
        >
          {t("mailList.batchDelete")}
        </Button>
      </div>
    </div>
  );
}

export function MailListEmptyState({
  noAccounts = false,
}: {
  noAccounts?: boolean;
}) {
  const { t } = useI18n();
  const { workspace, mailStore } = useApp();
  if (noAccounts || workspace.accounts.length === 0) {
    return (
      <div className="list-empty-state">
        <span className="list-empty-icon-box" aria-hidden="true">
          <Icon name="mail" size={22} />
        </span>
        <div
          style={{ fontWeight: 700, fontSize: 14, color: "var(--text-ink)" }}
        >
          {t("mailList.emptyNoAccountTitle")}
        </div>
        <Button
          style={{ height: 36, padding: "0 16px" }}
          onClick={() => workspace.setOverlay({ type: "add-account" })}
        >
          <Icon name="plus" size={13} /> {t("sidebar.addFirstAccount")}
        </Button>
      </div>
    );
  }

  const { searchQuery, activeAccountId, activeLabelId, filterTab } = mailStore;
  const hasFilters = Boolean(
    searchQuery || activeAccountId || activeLabelId || filterTab !== "all",
  );

  return (
    <div className="list-empty-state">
      <Icon name={searchQuery ? "search" : "inbox"} size={28} />
      <div style={{ fontWeight: 600, color: "var(--text-ink)" }}>
        {t(
          searchQuery
            ? "mailList.emptyNoMatchTitle"
            : "mailList.emptyFolderTitle",
        )}
      </div>
      <div style={{ fontSize: 12, maxWidth: 240 }}>
        {t(
          searchQuery
            ? "mailList.emptyNoMatchDesc"
            : "mailList.emptyFolderDesc",
        )}
      </div>
      {hasFilters && (
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            mailStore.setSearchQuery("");
            mailStore.setFilterTab("all");
            mailStore.resetAdvSearch();
            mailStore.selectFolder("inbox");
          }}
        >
          {t("mailList.resetFilters")}
        </Button>
      )}
    </div>
  );
}

export function MailListLoadError({
  detail,
  onRetry,
}: {
  detail: string;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  return (
    <div className="list-empty-state" role="alert">
      <Icon name="alertCircle" size={28} />
      <div style={{ fontWeight: 600, color: "var(--text-ink)" }}>
        {t("mailList.loadListFailedTitle")}
      </div>
      {detail && <div style={{ fontSize: 12, maxWidth: 260 }}>{detail}</div>}
      <Button variant="secondary" size="sm" onClick={onRetry}>
        {t("mailList.retryLoadMoreBtn")}
      </Button>
    </div>
  );
}
