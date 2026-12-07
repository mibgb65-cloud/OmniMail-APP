import { useI18n } from "../../../i18n";
import type { AgentEngineStatus, LocalCliEngineId } from "../../../types/agent";
import { AgentModelPicker } from "../../ai/AgentModelPicker";

export function LocalAgentEngineRow({
  engine,
  isDefault,
  selectedModel,
  loggingIn,
  onSelectModel,
  onStartLogin,
  onSetDefault,
}: {
  engine: AgentEngineStatus;
  isDefault: boolean;
  selectedModel: string;
  loggingIn: boolean;
  onSelectModel: (model: string) => void;
  onStartLogin: () => void;
  onSetDefault: () => void;
}) {
  const { t } = useI18n();
  const badgeKey = !engine.installed
    ? "agentCopilot.settingsNotInstalledBadge"
    : engine.authenticated
      ? "agentCopilot.settingsReadyBadge"
      : "agentCopilot.settingsLoginRequiredBadge";
  const detailLine = [engine.version, t(badgeKey), engine.statusSummary]
    .filter(Boolean)
    .join(" · ");

  return (
    <div className="agent-engine-setting-row" data-active={isDefault}>
      <div style={{ minWidth: 0, flex: 1 }}>
        <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
          <strong style={{ fontSize: 12.5 }}>{engine.name}</strong>
          <span className="agent-proto-tag" data-engine={engine.id}>
            {engine.protocolLabel}
          </span>
        </div>
        <div className="text-xs text-muted truncate" style={{ marginTop: 3 }}>
          {detailLine}
        </div>
      </div>

      <div
        className="row"
        style={{
          gap: 6,
          flexShrink: 0,
          flexWrap: "wrap",
          justifyContent: "flex-end",
        }}
      >
        {engine.installed && (
          <AgentModelPicker
            value={selectedModel}
            defaultModel={engine.defaultModel}
            models={engine.models}
            ariaLabel={`${engine.name} · ${t("agentCopilot.modelPickerAria")}`}
            onChange={onSelectModel}
          />
        )}
        {((engine.installed && !engine.authenticated) ||
          (!engine.installed && engine.canAutoInstall)) && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={loggingIn}
            onClick={onStartLogin}
          >
            {t(
              !engine.installed
                ? loggingIn
                  ? "agentCopilot.guideAutoInstallingBtn"
                  : "agentCopilot.guideAutoInstallBtn"
                : loggingIn
                  ? "agentCopilot.guideLoggingInBtn"
                  : "agentCopilot.guideLoginBtn",
            )}
          </button>
        )}
        {isDefault ? (
          <span className="agent-active-pill">
            {t("agentCopilot.settingsEngineActiveBadge")}
          </span>
        ) : (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={onSetDefault}
          >
            {t("agentCopilot.settingsSetDefaultBtn")}
          </button>
        )}
      </div>
    </div>
  );
}

export type { LocalCliEngineId };
