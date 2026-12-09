import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarAgentToggle({ isMac }: { isMac: boolean }) {
  const { workspace, aiStore, agentStore } = useApp();
  const { t } = useI18n();
  const activeEngine = agentStore?.activeEngine ?? "omni";
  const aiOpen = Boolean(aiStore?.aiOpen);
  const mcpLive = Boolean(agentStore?.mcpSessionLive);
  const engine = engineDisplayLabel(activeEngine);
  const label =
    activeEngine === "omni"
      ? t("agentCopilot.topbarToggleOmni")
      : t("agentCopilot.topbarToggleLabel", { engine });
  const shortcut = isMac ? "⌘J" : "Ctrl+J";

  return (
    <Tooltip label={label} shortcut={shortcut}>
      <button
        type="button"
        id="global-agent-toggle"
        className="icon-btn icon-btn-bordered topbar-agent-btn"
        data-active={aiOpen ? "true" : undefined}
        data-live={mcpLive ? "true" : undefined}
        aria-controls="mail-ai-pane"
        aria-expanded={aiOpen}
        aria-label={label}
        onClick={() => {
          workspace.setLeftNavOpen?.(false);
          aiStore?.setAiOpen((v) => !v);
        }}
      >
        <Icon name="sparkle" size={15} />
        {mcpLive && (
          <span className="topbar-agent-live-dot" aria-hidden="true" />
        )}
      </button>
    </Tooltip>
  );
}
