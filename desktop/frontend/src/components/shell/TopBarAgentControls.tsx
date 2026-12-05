import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarMcpLiveChip() {
  const { viewport, agentStore } = useApp();
  const { t } = useI18n();
  if (viewport === "compact" || !agentStore?.mcpSessionLive) return null;

  const engine = engineDisplayLabel(agentStore.activeEngine ?? "omni");
  return (
    <span className="topbar-mcp-live-chip" role="status">
      <span className="topbar-mcp-live-dot" aria-hidden="true" />
      <span>{t("agentCopilot.mcpLiveChip", { engine })}</span>
    </span>
  );
}

export function TopBarAgentToggle({ isMac }: { isMac: boolean }) {
  const { viewport, workspace, aiStore, agentStore } = useApp();
  const { t } = useI18n();
  const isCompact = viewport === "compact";
  const activeEngine = agentStore?.activeEngine ?? "omni";
  const aiOpen = Boolean(aiStore?.aiOpen);
  const engine = engineDisplayLabel(activeEngine);
  const label =
    activeEngine === "omni"
      ? t("agentCopilot.topbarToggleOmni")
      : t("agentCopilot.topbarToggleLabel", { engine });
  const shortcut = isMac ? "⌘J" : "Ctrl+J";

  return (
    <Tooltip label={t("agentCopilot.topbarToggleTip")} shortcut={shortcut}>
      <button
        type="button"
        id="global-agent-toggle"
        className="topbar-agent-btn"
        data-active={aiOpen ? "true" : undefined}
        aria-controls="mail-ai-pane"
        aria-expanded={aiOpen}
        aria-label={label}
        onClick={() => {
          workspace.setLeftNavOpen?.(false);
          aiStore?.setAiOpen((v) => !v);
        }}
      >
        <Icon name="sparkle" size={14} />
        {!isCompact && <span>{label}</span>}
        {viewport === "wide" && (
          <kbd className="topbar-agent-kbd">{shortcut}</kbd>
        )}
      </button>
    </Tooltip>
  );
}
