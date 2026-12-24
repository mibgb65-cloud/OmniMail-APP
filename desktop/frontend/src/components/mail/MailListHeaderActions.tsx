import { useRef, useState } from "react";
import { ActionMenu, type ActionMenuEntry } from "../common/ActionMenu";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { MarkAllReadButton } from "./MarkAllReadButton";

export function MailListHeaderActions({
  isBusy,
  readOnlyExit,
  trashCount,
}: {
  isBusy: boolean;
  readOnlyExit: boolean;
  trashCount: number;
}) {
  const { t } = useI18n();
  const { workspace, mailStore, triggerSyncAll } = useApp();
  const { activeFolder } = mailStore;

  const [anchor, setAnchor] = useState<DOMRect | null>(null);
  const more = useRef<HTMLButtonElement>(null);
  if (readOnlyExit) return null;
  const items: ActionMenuEntry[] = [
    {
      label: t("mailList.advancedFilterTip"),
      icon: "filter",
      onSelect: () => workspace.setOverlay({ type: "advanced-search" }),
    },
  ];
  if (
    !["trash", "spam", "outbox", "drafts", "scheduled"].includes(activeFolder)
  )
    items.push({
      label: t("workflow.runTitle"),
      icon: "zap",
      onSelect: () =>
        workspace.setOverlay({
          type: "manual-automation",
          ids: mailStore.checkedIds,
        }),
    });
  if (activeFolder === "trash" && trashCount > 0)
    items.push({
      label: t("common.clear"),
      icon: "trash",
      danger: true,
      onSelect: () =>
        workspace.setOverlay({
          type: "danger-confirm",
          kind: "empty-trash",
          targetLabel: t("mailList.trashTargetCount", { count: trashCount }),
        }),
    });
  return (
    <div className="row list-head-actions">
      {!["drafts", "outbox", "scheduled"].includes(activeFolder) && (
        <MarkAllReadButton busy={isBusy} />
      )}
      <Tooltip label={t("mailList.refreshSyncTip")} shortcut="Ctrl+R">
        <Button
          variant="icon"
          className={`list-head-icon-btn${isBusy ? " is-spinning" : ""}`}
          onClick={triggerSyncAll}
          aria-label={t("mailList.refreshSyncTip")}
        >
          <Icon name="refresh" size={13} />
        </Button>
      </Tooltip>

      <Tooltip label={t("reader.moreActionsTip")}>
        <Button
          variant="icon"
          className="list-head-icon-btn"
          ref={more}
          aria-label={t("reader.moreActionsTip")}
          aria-expanded={!!anchor}
          aria-haspopup="menu"
          onMouseDown={(event) => event.stopPropagation()}
          onClick={(event) =>
            setAnchor(
              anchor ? null : event.currentTarget.getBoundingClientRect(),
            )
          }
        >
          <Icon name="more" size={16} />
        </Button>
      </Tooltip>
      {anchor && (
        <ActionMenu
          x={anchor.left}
          y={anchor.bottom + 4}
          items={items}
          onClose={() => {
            setAnchor(null);
            more.current?.focus({ preventScroll: true });
          }}
        />
      )}
    </div>
  );
}
