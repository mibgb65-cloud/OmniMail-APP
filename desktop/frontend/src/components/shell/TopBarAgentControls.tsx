import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import { AgentLogo } from "../ai/AgentLogo";
import { Tooltip } from "../common/Tooltip";

export function TopBarAgentToggle({ isMac }: { isMac: boolean }) {
  const { workspace, aiStore, agentStore } = useApp();
  const { t } = useI18n();
  const activeEngine = agentStore?.activeEngine ?? "codex";
  const aiOpen = Boolean(aiStore?.aiOpen);
  const mcpLive = Boolean(agentStore?.mcpSessionLive);
  const engine = engineDisplayLabel(activeEngine);
  const label = t("agentCopilot.topbarToggleLabel", { engine });
  const shortcut = isMac ? "⌘J" : "Ctrl+J";

  return (
    <Tooltip label={label} shortcut={shortcut}>
      <Button
        variant="plain"
        id="global-agent-toggle"
        className="topbar-agent-btn"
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
        <AgentLogo engine={activeEngine} />
        <span>{engine}</span>
        {mcpLive && (
          <span className="topbar-agent-live-dot" aria-hidden="true" />
        )}
      </Button>
    </Tooltip>
  );
}
