import { useApp } from "../../state/AppContext";
import { CustomSelect } from "../common/CustomSelect";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import type { AgentSession, LocalCliEngineId } from "../../types/agent";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { AgentSessionPopover } from "./AgentSessionPopover";

export function AgentCopilotHeader({
  engine,
  isRunning = false,
  sessions,
  activeSessionId,
  onSelectSession,
  onNewSession,
  onOpenSettings,
  onClose,
}: {
  engine: LocalCliEngineId;
  isRunning?: boolean;
  sessions: AgentSession[];
  activeSessionId: string;
  onSelectSession: (id: string) => void;
  onNewSession: () => void;
  onOpenSettings: () => void;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const { agentStore } = useApp();
  const locked = isRunning || agentStore.maintaining || agentStore.probing;
  const sessionLocked = locked || agentStore.sessionLoad?.loading;
  const engines = agentStore.engines.length
    ? agentStore.engines
    : [{ id: engine }];

  return (
    <div className="ai-header agent-copilot-header">
      <div className="agent-header-meta">
        <CustomSelect
          compact
          value={engine}
          ariaLabel={t("codexUi.select")}
          disabled={locked}
          options={engines.map(({ id }) => ({
            value: id,
            label: engineDisplayLabel(id),
          }))}
          onChange={(value) =>
            void agentStore.setDefaultCliEngine(value as LocalCliEngineId)
          }
        />
      </div>

      <div className="agent-header-actions">
        <div className="agent-header-tools">
          <AgentSessionPopover
            locked={sessionLocked}
            loading={agentStore.probing || agentStore.sessionLoad?.loading}
            manageSession={agentStore.manageSession}
            sessions={sessions}
            activeSessionId={activeSessionId}
            onSelectSession={onSelectSession}
          />
          <Tooltip label={t("agentCopilot.newSessionBtn")}>
            <Button
              variant="iconCompact"
              className="agent-hdr-icon-btn"
              aria-label={t("agentCopilot.newSessionBtn")}
              disabled={sessionLocked}
              onClick={onNewSession}
            >
              <Icon name="plus" size={18} />
            </Button>
          </Tooltip>
          <Tooltip label={t("ai.settingsTip")}>
            <Button
              variant="iconCompact"
              className="agent-hdr-icon-btn"
              aria-label={t("ai.settingsTip")}
              onClick={onOpenSettings}
            >
              <Icon name="adjustments" size={18} />
            </Button>
          </Tooltip>
        </div>
        <Tooltip label={t("agentCopilot.closeAria")} shortcut="Esc">
          <Button
            variant="iconCompact"
            className="agent-hdr-icon-btn agent-collapse-btn"
            aria-label={t("agentCopilot.closeAria")}
            onClick={onClose}
          >
            <Icon name="collapseRight" size={20} />
          </Button>
        </Tooltip>
      </div>
    </div>
  );
}
