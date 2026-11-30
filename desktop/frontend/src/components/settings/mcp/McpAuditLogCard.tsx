import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpAuditLog } from "../../../types/mcp";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";

function formatClock(unixMs: number): string {
  const d = new Date(unixMs);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

export function McpAuditLogCard() {
  const { workspace, mcpStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;

  const resolveBadge = (log: McpAuditLog) => {
    switch (log.status) {
      case "pending_approval":
        return { label: t("mcp.auditTagPending"), cls: "is-warning" };
      case "blocked_sensitive":
        return { label: t("mcp.auditTagHardBlocked"), cls: "is-danger" };
      case "redacted":
        return { label: t("mcp.auditTagRedacted"), cls: "is-ai" };
      case "denied":
        return { label: t("mcp.auditTagDenied"), cls: "is-danger" };
      case "error":
        return { label: t("mcp.auditTagError"), cls: "is-danger" };
      default:
        return { label: t("mcp.auditTagAllowed"), cls: "is-success" };
    }
  };

  const handleJumpToApproval = (approvalId?: string) => {
    if (approvalId) mcpStore.setFocusedApprovalId(approvalId);
    workspace.setOverlay({ type: "none" });
  };

  return (
    <div className="mcp-section-card">
      <div className="mcp-section-head">
        <strong className="mcp-card-title">{t("mcp.auditSectionTitle")}</strong>
        <div className="mcp-audit-filters">
          <button
            type="button"
            className={`mcp-filter-pill ${mcpStore.auditFilter === "all" ? "is-active" : ""}`}
            onClick={() => void mcpStore.changeAuditFilter("all")}
          >
            {t("mcp.filterAll")}
          </button>
          <button
            type="button"
            className={`mcp-filter-pill is-warning ${mcpStore.auditFilter === "pending_approval" ? "is-active" : ""}`}
            onClick={() => void mcpStore.changeAuditFilter("pending_approval")}
          >
            {t("mcp.filterPending", { count: st.pendingApprovalCount })}
          </button>
          <button
            type="button"
            className={`mcp-filter-pill is-danger ${mcpStore.auditFilter === "blocked" ? "is-active" : ""}`}
            onClick={() => void mcpStore.changeAuditFilter("blocked")}
          >
            {t("mcp.filterBlocked", { count: st.hardBlockedTodayCount })}
          </button>
          {mcpStore.auditLogs.length > 0 && (
            <button
              type="button"
              className="mcp-inline-copy-btn"
              onClick={() => void mcpStore.clearLogs()}
            >
              {t("mcp.clearAuditBtn")}
            </button>
          )}
        </div>
      </div>

      {mcpStore.auditLogs.length === 0 ? (
        <div className="mcp-empty-box">{t("mcp.emptyAuditHint")}</div>
      ) : (
        <FadeScroll
          className="mcp-audit-scroll"
          surface="--mcp-audit-fade-bg"
          label={t("mcp.auditSectionTitle")}
        >
          <div className="mcp-audit-list">
            {mcpStore.auditLogs.map((log) => {
              const badge = resolveBadge(log);
              const isPending =
                log.status === "pending_approval" &&
                Boolean(
                  log.approvalId &&
                  mcpStore.approvals.some((a) => a.id === log.approvalId),
                );
              const isBlocked =
                log.status === "blocked_sensitive" ||
                log.status === "denied" ||
                log.status === "error";

              return (
                <div
                  key={log.id}
                  className={`mcp-audit-row ${isPending ? "is-pending" : ""}`}
                >
                  <div className="mcp-audit-left">
                    <span className="mcp-audit-clock">
                      {formatClock(log.createdAt)}
                    </span>
                    <span className={`mcp-audit-tag ${badge.cls}`}>
                      {badge.label}
                    </span>
                    <span className="mcp-audit-client">
                      {log.clientName || "MCP Client"}
                    </span>
                    <code className="mcp-audit-tool">{log.toolName}</code>
                    <span className="mcp-audit-summary truncate">
                      {log.targetSummary}
                    </span>
                  </div>

                  <div className="mcp-audit-right">
                    {isPending ? (
                      <button
                        type="button"
                        className="mcp-jump-approve-btn"
                        onClick={() => handleJumpToApproval(log.approvalId)}
                      >
                        {t("mcp.goToApproveBtn")}
                      </button>
                    ) : (
                      <span
                        className={`mcp-audit-status-text ${isBlocked ? "is-blocked" : "is-allowed"}`}
                      >
                        {isBlocked
                          ? t("mcp.statusBlockedLabel")
                          : t("mcp.statusAllowedLabel")}
                      </span>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </FadeScroll>
      )}
    </div>
  );
}
