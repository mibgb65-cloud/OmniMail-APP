import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { MailViewModeSwitch } from "./chat/MailViewModeSwitch";
import { MarkAllReadButton } from "./MarkAllReadButton";

export function MailListHeaderActions({
  isBusy,
  isCompact,
  readOnlyExit,
  trashCount,
}: {
  isBusy: boolean;
  isCompact: boolean;
  readOnlyExit: boolean;
  trashCount: number;
}) {
  const { t } = useI18n();
  const { workspace, mailStore, triggerSyncAll } = useApp();
  const { activeFolder } = mailStore;

  return (
    <div className="row" style={{ gap: 5, flexShrink: 0 }}>
      <MailViewModeSwitch readOnly={readOnlyExit} />
      {activeFolder === "trash" && trashCount > 0 && (
        <button
          type="button"
          className="btn btn-sm btn-danger-soft"
          onClick={() =>
            workspace.setOverlay({
              type: "danger-confirm",
              kind: "empty-trash",
              targetLabel: t("mailList.trashTargetCount", {
                count: trashCount,
              }),
            })
          }
        >
          {t("common.clear")}
        </button>
      )}
      {!readOnlyExit &&
        !["drafts", "outbox", "scheduled"].includes(activeFolder) && (
          <MarkAllReadButton busy={isBusy} />
        )}
      {!isCompact && (
        <Tooltip label={t("mailList.refreshSyncTip")} shortcut="Ctrl+R">
          <button
            type="button"
            className={`icon-btn icon-btn-bordered list-head-icon-btn${isBusy ? " is-spinning" : ""}`}
            onClick={triggerSyncAll}
            aria-label={t("mailList.refreshSyncTip")}
          >
            <Icon name="refresh" size={13} />
          </button>
        </Tooltip>
      )}
      <Tooltip label={t("mailList.advancedFilterTip")}>
        <button
          type="button"
          className="icon-btn icon-btn-bordered list-head-icon-btn"
          onClick={() => workspace.setOverlay({ type: "advanced-search" })}
          aria-label={t("mailList.advancedFilterTip")}
        >
          <Icon name="filter" size={13} />
        </button>
      </Tooltip>
    </div>
  );
}
