import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpAuditLog } from "../../../types/mcp";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";

function formatClock(unixMs: number): string {
  const d = new Date(unixMs);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function McpAuditLogCard() {
  const { workspace, mcpStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;
  const [manualExpanded, setManualExpanded] = useState<boolean | null>(null);

  const expanded = manualExpanded ?? st.pendingApprovalCount > 0;
  const guardedCount = st.guardedTodayCount ?? st.hardBlockedTodayCount;

  const resolveSingleStatus = (log: McpAuditLog) => {
    if (log.toolName === "initialize") {
      return { text: t("mcp.auditTagHandshake"), cls: "is-muted" };
    }
    switch (log.status) {
      case "pending_approval":
        return { text: t("mcp.statusResolvedLabel"), cls: "is-muted" };
      case "redacted":
        return { text: t("mcp.auditTagRedacted"), cls: "is-pill-ai" };
      case "blocked_sensitive":
        return { text: t("mcp.auditTagHardBlocked"), cls: "is-pill-danger" };
      case "denied":
        return { text: t("mcp.auditTagDenied"), cls: "is-pill-danger" };
      case "error":
        return { text: t("mcp.auditTagError"), cls: "is-pill-danger" };
      default:
        return { text: t("mcp.auditTagAllowed"), cls: "is-allowed" };
    }
  };

  const handleJumpToApproval = (approvalId?: string) => {
    if (approvalId) mcpStore.setFocusedApprovalId(approvalId);
    workspace.setOverlay({ type: "none" });
  };

  return (
    <div className="settings-card mcp-audit-card">
      <div className="mcp-card-head">
        <div className="mcp-audit-head-left">
          <strong className="mcp-card-title">
            {t("mcp.auditSectionTitle")}
          </strong>
          <span className="mcp-audit-inline-stats">
            {t("mcp.auditInlineStats", {
              calls: st.todayCallCount,
              guarded: guardedCount,
            })}
          </span>
        </div>

        <div className="mcp-audit-filters">
          {expanded && (
            <>
              <div className="mcp-filter-group">
                {(
                  [
                    ["all", t("mcp.filterAll")],
                    [
                      "pending_approval",
                      t("mcp.filterPending", {
                        count: st.pendingApprovalCount,
                      }),
                    ],
                    [
                      "blocked",
                      t("mcp.filterBlocked", { count: guardedCount }),
                    ],
                  ] as const
                ).map(([id, label]) => (
                  <button
                    key={id}
                    type="button"
                    className={`mcp-filter-item ${mcpStore.auditFilter === id ? "is-active" : ""}`}
                    onClick={() => void mcpStore.changeAuditFilter(id)}
                  >
                    {label}
                  </button>
                ))}
              </div>
              {mcpStore.auditLogs.length > 0 && (
                <button
                  type="button"
                  className="mcp-inline-copy-btn"
                  onClick={() => void mcpStore.clearLogs()}
                >
                  {t("mcp.clearAuditBtn")}
                </button>
              )}
            </>
          )}

          <button
            type="button"
            className="mcp-audit-toggle-btn"
            aria-expanded={expanded}
            onClick={() => setManualExpanded(!expanded)}
          >
            <span>
              {expanded ? t("mcp.collapseAuditBtn") : t("mcp.expandAuditBtn")}
            </span>
            <Icon name={expanded ? "chevronUp" : "chevronDown"} size={12} />
          </button>
        </div>
      </div>

      {expanded &&
        (mcpStore.auditLogs.length === 0 ? (
          <div className="mcp-empty-box">{t("mcp.emptyAuditHint")}</div>
        ) : (
          <FadeScroll
            className="mcp-audit-scroll"
            surface="--mcp-audit-fade-bg"
            label={t("mcp.auditSectionTitle")}
          >
            <div className="mcp-audit-list">
              {mcpStore.auditLogs.map((log) => {
                const isPending =
                  log.status === "pending_approval" &&
                  Boolean(
                    log.approvalId &&
                    mcpStore.approvals.some((a) => a.id === log.approvalId),
                  );
                const rightSt = resolveSingleStatus(log);

                return (
                  <div
                    key={log.id}
                    className={`mcp-audit-row ${isPending ? "is-pending" : ""}`}
                  >
                    <div className="mcp-audit-left">
                      <span className="mcp-audit-clock">
                        {formatClock(log.createdAt)}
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
                        <span className={`mcp-audit-status ${rightSt.cls}`}>
                          {rightSt.text}
                        </span>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          </FadeScroll>
        ))}
    </div>
  );
}
