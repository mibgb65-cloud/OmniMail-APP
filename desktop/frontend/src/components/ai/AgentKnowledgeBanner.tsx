import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function AgentKnowledgeBanner() {
  const { agentStore } = useApp();
  const { t } = useI18n();
  const { dir, name } = agentStore.kbScan;
  const bound = !!dir.trim();
  const label = bound
    ? t("agentCopilot.kbBoundLabel", { name: name || dir })
    : t("codexUi.addKB");
  const changeLabel = bound
    ? t("agentCopilot.kbChangeBtn")
    : t("agentCopilot.kbBindBtn");
  return (
    <div className="agent-kb-banner" data-bound={bound}>
      <Tooltip
        label={bound ? label + " · " + changeLabel + " · " + dir : label}
      >
        <Button
          variant="plain"
          className="agent-kb-pick"
          aria-label={changeLabel + " · " + label}
          onClick={() => void agentStore.pickKnowledgeDir()}
        >
          <Icon name="folder" size={15} />
          <span className="truncate">
            {bound
              ? t("codexUi.readOnlyFolder", { name: name || dir })
              : t("codexUi.addKB")}
          </span>
        </Button>
      </Tooltip>
      {bound && (
        <Tooltip label={t("agentCopilot.kbRemoveBtn")}>
          <Button
            variant="iconCompact"
            className="agent-kb-remove"
            aria-label={t("agentCopilot.kbRemoveBtn") + " · " + label}
            onClick={() => void agentStore.clearKnowledgeDir()}
          >
            <Icon name="x" size={12} />
          </Button>
        </Tooltip>
      )}
    </div>
  );
}
