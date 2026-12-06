import { useI18n } from "../../i18n";
import type { AgentSession } from "../../types/agent";
import type { AgentCredentialMode } from "../../types/settings";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { AgentSessionPopover } from "./AgentSessionPopover";

export function AgentCopilotHeader({
  isCli,
  isRunning = false,
  credMode,
  sessions,
  activeSessionId,
  onSelectSession,
  onNewSession,
  onOpenSettings,
  onClose,
}: {
  isCli: boolean;
  isRunning?: boolean;
  credMode: AgentCredentialMode;
  sessions: AgentSession[];
  activeSessionId: string;
  onSelectSession: (id: string) => void;
  onNewSession: () => void;
  onOpenSettings: () => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const credFull = t(
    credMode === "isolated"
      ? "agentCopilot.credIsolatedBadge"
      : "agentCopilot.credReuseBadge",
  );
  const credShort = t(
    credMode === "isolated"
      ? "agentCopilot.credIsolatedShort"
      : "agentCopilot.credReuseShort",
  );

  return (
    <div className="ai-header agent-copilot-header">
      <div className="agent-header-meta">
        <span
          className="topbar-mcp-live-dot"
          data-busy={isRunning ? "true" : "false"}
          aria-hidden="true"
        />
        <span className="ai-title truncate">{t("agentCopilot.paneTitle")}</span>
        {isCli && (
          <Tooltip label={credFull}>
            <span className="agent-cred-badge" data-mode={credMode}>
              <Icon name="shield" size={10} />
              <span className="agent-cred-full">{credFull}</span>
              <span className="agent-cred-short">{credShort}</span>
            </span>
          </Tooltip>
        )}
      </div>

      <div className="agent-header-actions">
        {isCli && (
          <>
            <AgentSessionPopover
              sessions={sessions}
              activeSessionId={activeSessionId}
              onSelectSession={onSelectSession}
              onNewSession={onNewSession}
            />
            <Tooltip label={t("agentCopilot.newSessionBtn")}>
              <button
                type="button"
                className="btn-icon agent-hdr-icon-btn"
                aria-label={t("agentCopilot.newSessionBtn")}
                onClick={onNewSession}
              >
                <Icon name="plus" size={13} />
              </button>
            </Tooltip>
          </>
        )}
        <Tooltip label={t("ai.settingsTip")}>
          <button
            type="button"
            className="btn-icon agent-hdr-icon-btn"
            aria-label={t("ai.settingsTip")}
            onClick={onOpenSettings}
          >
            <Icon name="sliders" size={13} />
          </button>
        </Tooltip>
        <Tooltip label={t("agentCopilot.closeAria")} shortcut="Esc">
          <button
            type="button"
            className="btn-icon agent-hdr-icon-btn"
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
