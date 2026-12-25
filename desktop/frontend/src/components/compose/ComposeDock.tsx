import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function ComposeDock() {
  const { workspace, composeStore } = useApp();
  const { t, formatTime, localizeText } = useI18n();
  const draft = composeStore.draft;
  if (!draft || !draft.minimized) return null;

  return (
    <div
      className="compose-dock"
      role="region"
      aria-label={t("compose.dockAria")}
    >
      <div className="compose-dock-summary">
        <div
          className="compose-dock-title truncate"
          title={localizeText(draft.subject)}
        >
          {localizeText(draft.subject) || t("compose.untitledDraft")}
        </div>
        <div className="compose-saved truncate">
          {t("compose.dockSavedSub", { time: formatTime(draft.savedAt) })}
        </div>
      </div>
      <div className="row" style={{ gap: 4, flexShrink: 0 }}>
        <Button
          variant="base"
          size="sm"
          className="compose-dock-expand"
          onClick={() => composeStore.updateDraft({ minimized: false })}
        >
          {t("compose.expandBtn")}
        </Button>
        <Tooltip label={t("compose.deleteDraftTip")} placement="top">
          <Button
            variant="iconCompact"
            aria-label={t("compose.deleteDraftTip")}
            onClick={() =>
              workspace.setOverlay({
                type: "danger-confirm",
                kind: "discard-draft",
              })
            }
          >
            <Icon name="x" size={14} />
          </Button>
        </Tooltip>
      </div>
    </div>
  );
}
