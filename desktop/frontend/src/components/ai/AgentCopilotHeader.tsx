import { useI18n } from "../../i18n";
import type { AgentCredentialMode } from "../../types/settings";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

const hdrBtnStyle = { width: 26, height: 26 };

export function AgentCopilotHeader({
  isCli,
  credMode,
  onNewSession,
  onOpenSettings,
  onClose,
}: {
  isCli: boolean;
  credMode: AgentCredentialMode;
  onNewSession: () => void;
  onOpenSettings: () => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  return (
    <div className="ai-header">
      <div className="agent-header-meta">
        <span className="topbar-mcp-live-dot" aria-hidden="true" />
        <span className="ai-title truncate">{t("agentCopilot.paneTitle")}</span>
        {isCli && (
          <span className="agent-cred-badge" data-mode={credMode}>
            {t(
              credMode === "isolated"
                ? "agentCopilot.credIsolatedBadge"
                : "agentCopilot.credReuseBadge",
            )}
          </span>
        )}
      </div>

      <div className="row" style={{ gap: 4, flexShrink: 0 }}>
        {isCli && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            style={{ height: 24, padding: "0 8px", fontSize: 11 }}
            onClick={onNewSession}
          >
            {t("agentCopilot.newSessionBtn")}
          </button>
        )}
        <Tooltip label={t("ai.settingsTip")}>
          <button
            type="button"
            className="btn-icon"
            style={hdrBtnStyle}
            aria-label={t("ai.settingsTip")}
            onClick={onOpenSettings}
          >
            <Icon name="sliders" size={13} />
          </button>
        </Tooltip>
        <Tooltip label={t("agentCopilot.closeAria")} shortcut="Esc">
          <button
            type="button"
            className="btn-icon"
            style={hdrBtnStyle}
            aria-label={t("agentCopilot.closeAria")}
            onClick={onClose}
          >
            <Icon name="x" size={13} />
          </button>
        </Tooltip>
      </div>
    </div>
  );
}
