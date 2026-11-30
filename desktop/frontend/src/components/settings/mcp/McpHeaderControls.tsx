import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";

export function McpHeaderStatusBadge() {
  const { mcpStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;

  let tone: "running" | "paused" | "conflict" | "disabled" = "disabled";
  let label = t("mcp.badgeDisabled");
  if (st.errorCode === "ERR_MCP_PORT_IN_USE") {
    tone = "conflict";
    label = t("mcp.badgePortConflict");
  } else if (st.enabled && st.paused) {
    tone = "paused";
    label = t("mcp.badgePaused");
  } else if (st.running) {
    tone = "running";
    label = t("mcp.badgeRunning");
  }

  return (
    <span className="mcp-status-badge" data-tone={tone}>
      <span className="mcp-status-dot" aria-hidden="true" />
      <span>{label}</span>
    </span>
  );
}
