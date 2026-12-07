import { useI18n } from "../../i18n";
import type { AgentKnowledgeScan } from "../../types/agent";
import { Icon } from "../common/Icon";

export function AgentKnowledgeBanner({
  scan,
  onPick,
  onClear,
}: {
  scan: AgentKnowledgeScan;
  onPick: () => void;
  onClear: () => void;
}) {
  const { t } = useI18n();
  const hasDir = Boolean(scan.dir.trim());

  return (
    <div className="agent-kb-banner">
      <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
        <Icon name="folder" size={13} />
        <span className="truncate" title={scan.dir || undefined}>
          {hasDir
            ? t("agentCopilot.kbBoundLabel", {
                name: scan.name || scan.dir,
              })
            : t("agentCopilot.kbUnboundLabel")}
        </span>
      </div>
      <div className="row" style={{ gap: 4, flexShrink: 0 }}>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          style={{ height: 22, padding: "0 7px", fontSize: 10 }}
          onClick={onPick}
        >
          {t(hasDir ? "agentCopilot.kbChangeBtn" : "agentCopilot.kbBindBtn")}
        </button>
        {hasDir && (
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            style={{ height: 22, padding: "0 6px", fontSize: 10 }}
            onClick={onClear}
          >
            {t("agentCopilot.kbRemoveBtn")}
          </button>
        )}
      </div>
    </div>
  );
}
