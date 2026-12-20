import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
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
      {activeFolder === "trash" && trashCount > 0 && (
        <Button
          variant="dangerSoft"
          size="sm"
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
        </Button>
      )}
      {!readOnlyExit &&
        !["drafts", "outbox", "scheduled"].includes(activeFolder) && (
          <MarkAllReadButton busy={isBusy} />
        )}
      {!isCompact && (
        <Tooltip label={t("mailList.refreshSyncTip")} shortcut="Ctrl+R">
          <Button
            variant="iconOutline"
            className={`list-head-icon-btn${isBusy ? " is-spinning" : ""}`}
            onClick={triggerSyncAll}
            aria-label={t("mailList.refreshSyncTip")}
          >
            <Icon name="refresh" size={13} />
          </Button>
        </Tooltip>
      )}
      <Tooltip label={t("mailList.advancedFilterTip")}>
        <Button
          variant="iconOutline"
          className="list-head-icon-btn"
          onClick={() => workspace.setOverlay({ type: "advanced-search" })}
          aria-label={t("mailList.advancedFilterTip")}
        >
          <Icon name="filter" size={13} />
        </Button>
      </Tooltip>
    </div>
  );
}
