import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpAuditLog } from "../../../types/mcp";

function formatClock(unixMs: number): string {
  const d = new Date(unixMs);
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function McpAuditLogCard() {
  const { workspace, mcpStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;
  const [confirming, setConfirming] = useState(false);
  const [clearing, setClearing] = useState(false);
  const clear = async () => {
    setClearing(true);
    try {
      await mcpStore.clearLogs();
      setConfirming(false);
    } catch (error) {
      await mcpStore.toastErr(error);
    } finally {
      setClearing(false);
    }
  };
  const guardedCount = st.guardedTodayCount ?? st.hardBlockedTodayCount;

  const resolveSingleStatus = (log: McpAuditLog) => {
    if (log.toolName === "initialize" && log.status === "allowed") {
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
      <div className="settings-item-title settings-section-head">
        <h3 className="settings-section-title">
          {t("settings.mcpAuditHeading")}
        </h3>
        <span className="mcp-audit-inline-stats">
          {t("mcp.auditInlineStats", {
            calls: st.todayCallCount,
            guarded: guardedCount,
          })}
        </span>
      </div>
      <div className="mcp-audit-filters">
        <div
          className="settings-choice"
          role="group"
          aria-label={t("mcp.auditSectionTitle")}
        >
          {(
            [
              ["all", t("mcp.filterAll")],
              [
                "pending_approval",
                t("mcp.filterPending", {
                  count: st.pendingApprovalCount,
                }),
              ],
              ["blocked", t("mcp.filterBlocked", { count: guardedCount })],
            ] as const
          ).map(([id, label]) => (
            <Button
              variant="plain"
              key={id}
              className="settings-choice-item"
              aria-pressed={mcpStore.auditFilter === id}
              onClick={() => {
                setConfirming(false);
                void mcpStore.changeAuditFilter(id);
              }}
            >
              {label}
            </Button>
          ))}
        </div>
        {mcpStore.auditLogs.length > 0 && !confirming && (
          <Button variant="ghost" size="sm" onClick={() => setConfirming(true)}>
            {t("mcp.clearAuditBtn")}
          </Button>
        )}
      </div>
      {confirming && (
        <div className="settings-row">
          <span role="status" className="text-xs text-muted">
            {t("mcp.clearAuditHint")}
          </span>
          <div className="settings-actions">
            <Button
              size="sm"
              variant="secondary"
              disabled={clearing}
              onClick={() => setConfirming(false)}
            >
              {t("mcp.cancelBtn")}
            </Button>
            <Button
              size="sm"
              variant="destructive"
              disabled={clearing}
              onClick={() => void clear()}
            >
              {t("mcp.confirmClear")}
            </Button>
          </div>
        </div>
      )}
      {mcpStore.auditLogs.length === 0 ? (
        <div className="mcp-empty-box">{t("mcp.emptyAuditHint")}</div>
      ) : (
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
                  <span
                    className="mcp-audit-clock"
                    title={new Date(log.createdAt).toLocaleString()}
                  >
                    {formatClock(log.createdAt)}
                  </span>
                  <span className="mcp-tag is-neutral">
                    {t(
                      log.internalAgent ? "access.internal" : "access.external",
                    )}
                  </span>
                  <span className="mcp-audit-client">
                    {log.clientName || "MCP Client"}
                  </span>
                  <code className="mcp-audit-tool">{log.toolName}</code>
                  <span className="mcp-audit-summary">{log.targetSummary}</span>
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
      )}
    </div>
  );
}
