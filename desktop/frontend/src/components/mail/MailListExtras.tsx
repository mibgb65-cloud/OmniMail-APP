import { useState, type ComponentProps } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon, type IconName } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { Button } from "../ui/button";
import { LabelPickerPopover } from "./LabelPickerPopover";

function BatchAction({
  label,
  icon,
  ...props
}: ComponentProps<"button"> & { label: string; icon: IconName }) {
  return (
    <Tooltip label={label}>
      <Button variant="icon" aria-label={label} {...props}>
        <Icon name={icon} size={15} />
      </Button>
    </Tooltip>
  );
}

export function MailListBatchBar() {
  const { t } = useI18n();
  const { workspace, mailStore, toastStore } = useApp();
  const { checkedIds } = mailStore;
  const [labelAnchor, setLabelAnchor] = useState<HTMLElement | null>(null);

  const pushInfo = (title: string) =>
    toastStore.pushToast({ tone: "info", title });

  return (
    <div className="batch-bar">
      <div className="batch-summary">
        <span role="status">
          {t("mailList.batchSelected", { count: checkedIds.length })}
        </span>
        <BatchAction
          icon="x"
          label={t("mailList.batchClearAria")}
          onClick={mailStore.clearChecked}
        />
      </div>
      <div className="batch-actions">
        <BatchAction
          icon="zap"
          label={t("workflow.runTitle")}
          onClick={() =>
            workspace.setOverlay({ type: "manual-automation", ids: checkedIds })
          }
        />
        <BatchAction
          icon="mailOpen"
          label={t("mailList.batchMarkRead")}
          onClick={() => {
            mailStore.markRead(checkedIds, false);
            pushInfo(t("toasts.markedReadCount", { count: checkedIds.length }));
          }}
        />
        <BatchAction
          icon="tag"
          label={t("labels.batchLabel")}
          data-batch-label-trigger="true"
          aria-haspopup="dialog"
          aria-expanded={labelAnchor !== null}
          onMouseDown={(e) => e.stopPropagation()}
          onClick={(e) => {
            const el = e.currentTarget;
            setLabelAnchor((prev) => (prev ? null : el));
          }}
        />
        {labelAnchor && (
          <LabelPickerPopover
            mailIds={checkedIds}
            anchorEl={labelAnchor}
            onClose={() => setLabelAnchor(null)}
          />
        )}
        <BatchAction
          icon="archive"
          label={t("mailList.batchArchive")}
          onClick={() => {
            mailStore.moveMails(checkedIds, "archive");
            pushInfo(t("toasts.batchArchived"));
          }}
        />
        <BatchAction
          icon="folder"
          label={t("mailList.batchMove")}
          onClick={() =>
            workspace.setOverlay({ type: "move-folder", mailIds: checkedIds })
          }
        />
        <BatchAction
          icon="trash"
          label={t("mailList.batchDelete")}
          className="danger"
          onClick={() => {
            mailStore.moveMails(checkedIds, "trash");
            pushInfo(t("toasts.batchMovedTrash"));
          }}
        />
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
