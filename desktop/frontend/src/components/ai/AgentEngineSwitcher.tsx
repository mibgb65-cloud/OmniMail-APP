import { useI18n } from "../../i18n";
import type { AgentEngineStatus } from "../../types/agent";
import type { AgentEngineId } from "../../types/settings";
import { Tooltip } from "../common/Tooltip";

const ENGINE_OPTIONS: ReadonlyArray<{
  id: AgentEngineId;
  fullKey:
    | "agentCopilot.engineOmni"
    | "agentCopilot.engineCodex"
    | "agentCopilot.engineClaude"
    | "agentCopilot.engineAgy";
  shortKey:
    | "agentCopilot.engineOmni"
    | "agentCopilot.engineCodexShort"
    | "agentCopilot.engineClaude"
    | "agentCopilot.engineAgyShort";
}> = [
  {
    id: "omni",
    fullKey: "agentCopilot.engineOmni",
    shortKey: "agentCopilot.engineOmni",
  },
  {
    id: "codex",
    fullKey: "agentCopilot.engineCodex",
    shortKey: "agentCopilot.engineCodexShort",
  },
  {
    id: "claude",
    fullKey: "agentCopilot.engineClaude",
    shortKey: "agentCopilot.engineClaude",
  },
  {
    id: "agy",
    fullKey: "agentCopilot.engineAgy",
    shortKey: "agentCopilot.engineAgyShort",
  },
];

export function AgentEngineSwitcher({
  activeEngine,
  engines,
  onSelect,
}: {
  activeEngine: AgentEngineId;
  engines: AgentEngineStatus[];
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
        const st = engines.find((e) => e.id === opt.id);
        const ready = Boolean(st?.installed && st?.authenticated);
        return (
          <Tooltip key={opt.id} label={t(opt.fullKey)}>
            <button
              type="button"
              role="tab"
              data-engine={opt.id}
              aria-selected={active}
              className="agent-engine-tab"
              onClick={() => onSelect(opt.id)}
            >
              {opt.id !== "omni" && (
                <span
                  className="agent-engine-ready-dot"
                  data-ready={ready}
                  aria-hidden="true"
                />
              )}
              <span className="agent-eng-full">{t(opt.fullKey)}</span>
              <span className="agent-eng-short">{t(opt.shortKey)}</span>
            </button>
          </Tooltip>
        );
      })}
    </div>
  );
}
