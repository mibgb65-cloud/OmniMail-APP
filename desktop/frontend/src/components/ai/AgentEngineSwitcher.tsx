import { useI18n } from "../../i18n";
import type { AgentEngineId } from "../../types/settings";

const ENGINE_OPTIONS: ReadonlyArray<{
  id: AgentEngineId;
  labelKey:
    | "agentCopilot.engineOmni"
    | "agentCopilot.engineCodex"
    | "agentCopilot.engineClaude"
    | "agentCopilot.engineAgy";
}> = [
  { id: "omni", labelKey: "agentCopilot.engineOmni" },
  { id: "codex", labelKey: "agentCopilot.engineCodex" },
  { id: "claude", labelKey: "agentCopilot.engineClaude" },
  { id: "agy", labelKey: "agentCopilot.engineAgy" },
];

export function AgentEngineSwitcher({
  activeEngine,
  onSelect,
}: {
  activeEngine: AgentEngineId;
  onSelect: (engine: AgentEngineId) => void;
}) {
  const { t } = useI18n();
  return (
    <div
      className="agent-engine-switcher"
      role="tablist"
      aria-label={t("agentCopilot.paneTitle")}
    >
      {ENGINE_OPTIONS.map((opt) => {
        const active = activeEngine === opt.id;
        return (
          <button
            key={opt.id}
            type="button"
            role="tab"
            data-engine={opt.id}
            aria-selected={active}
            className="agent-engine-tab"
            onClick={() => onSelect(opt.id)}
          >
            {t(opt.labelKey)}
          </button>
        );
      })}
    </div>
  );
}
