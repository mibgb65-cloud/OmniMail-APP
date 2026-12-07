import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import type { AgentEngineId } from "../../types/settings";

export function AgentInboxFocusBanner() {
  const { agentBridge } = useApp();
  const { t } = useI18n();
  const hi = agentBridge?.highlight;
  if (!hi || hi.mailIds.length === 0) return null;

  const engineLabel = engineDisplayLabel(hi.engine as AgentEngineId);

  return (
    <div className="agent-inbox-focus-banner" role="status">
      <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
        <span className="truncate">
          {t("agentCopilot.inboxFocusBanner", {
            engine: engineLabel,
            reason: hi.reason,
          })}
        </span>
        <span className="pill pill-neutral" style={{ flexShrink: 0 }}>
          {t("agentCopilot.inboxFocusBadge", { count: hi.mailIds.length })}
        </span>
      </div>
      <button
        type="button"
        className="btn btn-ghost btn-sm"
        style={{ height: 20, padding: "0 6px", fontSize: 10, flexShrink: 0 }}
        onClick={agentBridge.clearHighlight}
      >
        {t("agentCopilot.inboxFocusClear")}
      </button>
    </div>
  );
}
