import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";

export function McpHeaderStatusBadge() {
  const { mcpStore, workspace } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;

  let tone: "running" | "paused" | "conflict" | "disabled" = "disabled";
  let label = t("mcp.badgeDisabled");
  if (st.profileLocked) {
    tone = "paused";
    label = t("mcp.badgeLocked");
  } else if (st.errorCode === "ERR_MCP_PORT_IN_USE") {
    tone = "conflict";
    label = t("mcp.badgePortConflict");
  } else if (st.enabled && st.paused) {
    tone = "paused";
    label = t("mcp.badgePaused");
  } else if (st.running) {
    tone = "running";
    label = t("mcp.badgeRunning");
  } else if (st.enabled) {
    tone = "conflict";
    label = t("mcp.badgeUnavailable");
  }

  const pending = mcpStore.approvals?.[0];
  return (
    <>
      <span className="mcp-status-badge" data-tone={tone}>
        <span className="mcp-status-dot" aria-hidden="true" />
        <span>{t("access.externalStatus", { status: label })}</span>
      </span>
      {pending && (
        <Button
          size="sm"
          variant="ghost"
          className="mcp-jump-approve-btn"
          onClick={() => {
            mcpStore.setFocusedApprovalId(pending.id);
            workspace.setOverlay({ type: "none" });
          }}
        >
          {t("mcp.goToApproveBtn")}
        </Button>
      )}
    </>
  );
}
