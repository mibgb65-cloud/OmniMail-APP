import { Button } from "../../ui/button";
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
  const [expanded, setExpanded] = useState(false);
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
      <div className="settings-row">
        <div className="mcp-audit-head-left">
          <strong className="settings-section-title">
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
              <div className="settings-choice">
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
                  <Button
                    variant="plain"
                    key={id}
                    className="settings-choice-item"
                    aria-pressed={mcpStore.auditFilter === id}
                    onClick={() => void mcpStore.changeAuditFilter(id)}
                  >
                    {label}
                  </Button>
                ))}
              </div>
              {mcpStore.auditLogs.length > 0 && (
                <Button
                  variant="plain"
                  className="mcp-inline-copy-btn"
                  onClick={() => void mcpStore.clearLogs()}
                >
                  {t("mcp.clearAuditBtn")}
                </Button>
              )}
            </>
          )}

          <Button
            variant="plain"
            className="mcp-audit-toggle-btn"
            aria-expanded={expanded}
            onClick={() => setExpanded(!expanded)}
          >
            <span>
              {expanded ? t("mcp.collapseAuditBtn") : t("mcp.expandAuditBtn")}
            </span>
            <Icon name={expanded ? "chevronUp" : "chevronDown"} size={12} />
          </Button>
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
                        <Button
                          variant="plain"
                          className="mcp-jump-approve-btn"
                          onClick={() => handleJumpToApproval(log.approvalId)}
                        >
                          {t("mcp.goToApproveBtn")}
                        </Button>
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
