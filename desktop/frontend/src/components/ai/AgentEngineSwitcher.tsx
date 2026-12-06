import { useI18n } from "../../i18n";
import {
  engineDisplayLabel,
  isLocalCliEngine,
} from "../../state/agentTurnMerge";
import type { AgentEngineStatus, LocalCliEngineId } from "../../types/agent";
import type { AgentEngineId } from "../../types/settings";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function AgentEngineSwitcher({
  activeEngine,
  preferredCli,
  engines,
  onSelect,
}: {
  activeEngine: AgentEngineId;
  preferredCli: LocalCliEngineId;
  engines: AgentEngineStatus[];
  onSelect: (engine: AgentEngineId) => void;
}) {
  const { t } = useI18n();
  const isCliActive = isLocalCliEngine(activeEngine);
  const cliTarget = isCliActive ? activeEngine : preferredCli;
  const st = engines.find((e) => e.id === cliTarget);
  const ready = Boolean(st?.installed && st?.authenticated);
  const cliShort = engineDisplayLabel(cliTarget);
  const cliFull = t("agentCopilot.externalTabLabel", { engine: cliShort });

  return (
    <div
      className="agent-engine-switcher"
      role="tablist"
      aria-label={t("agentCopilot.paneTitle")}
    >
      <Tooltip label={t("agentCopilot.engineOmni")}>
        <button
          type="button"
          role="tab"
          data-engine="omni"
          aria-selected={!isCliActive}
          className="agent-engine-tab"
          onClick={() => onSelect("omni")}
        >
          <Icon name="sparkle" size={12} />
          <span className="truncate">{t("agentCopilot.engineOmni")}</span>
        </button>
      </Tooltip>

      <Tooltip label={t("agentCopilot.externalTabTip")}>
        <button
          type="button"
          role="tab"
          data-engine={cliTarget}
          aria-selected={isCliActive}
          className="agent-engine-tab"
          onClick={() => onSelect(cliTarget)}
        >
          <span
            className="agent-engine-ready-dot"
            data-ready={ready}
            aria-hidden="true"
          />
          <span className="agent-eng-full truncate">{cliFull}</span>
          <span className="agent-eng-short truncate">{cliShort}</span>
        </button>
      </Tooltip>
    </div>
  );
}
