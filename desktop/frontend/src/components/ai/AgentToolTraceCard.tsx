import { useState } from "react";
import { useI18n } from "../../i18n";
import type { AgentToolTraceItem } from "../../types/agent";
import { Icon, type IconName } from "../common/Icon";
import {
  AgentCollapseChevron,
  AgentCollapsePanel,
  normalizeDisplayTraces,
} from "./AgentCollapsePanel";

function resolveTraceIcon(status: string): IconName {
  if (status === "running") return "refresh";
  if (status === "blocked_sensitive") return "shieldWarning";
  if (status === "pending_approval") return "clock";
  if (status === "denied" || status === "error") return "ban";
  return "checkCircle";
}

export function AgentToolTraceCard({
  traces,
  onOpenDraft,
  onFocusApproval,
}: {
  traces: AgentToolTraceItem[];
  onOpenDraft: (draftId: string) => void;
  onFocusApproval: (approvalId: string) => void;
}) {
  const { t } = useI18n();
  const [expanded, setExpanded] = useState(true);
  const displayTraces = normalizeDisplayTraces(traces);
  if (!displayTraces.length) return null;

  const statusText = (status: string) => {
    if (status === "running") return t("agentCopilot.toolTraceRunning");
    if (status === "redacted") return t("agentCopilot.toolTraceRedacted");
    if (status === "blocked_sensitive")
      return t("agentCopilot.toolTraceBlocked");
    if (status === "denied" || status === "error")
      return t("agentCopilot.toolTraceDenied");
    return t("agentCopilot.toolTraceAllowed");
  };

  return (
    <div className="agent-trace-card" data-open={expanded ? "true" : "false"}>
      <button
        type="button"
        className="agent-trace-head"
        aria-expanded={expanded}
        onClick={() => setExpanded((v) => !v)}
      >
        <span className="row" style={{ gap: 6, minWidth: 0 }}>
          <AgentCollapseChevron open={expanded} />
          <span className="truncate">
            {t("agentCopilot.toolTraceHeader", { count: displayTraces.length })}
          </span>
        </span>
        <span className="agent-trace-audited">
          {t("agentCopilot.toolTraceAudited")}
        </span>
      </button>

      <AgentCollapsePanel open={expanded}>
        <div className="agent-trace-list">
          {displayTraces.map((item, idx) => {
            const hasApproval =
              Boolean(item.approvalId) || item.status === "pending_approval";
            return (
              <div
                key={`${item.toolName}-${idx}`}
                className="agent-trace-row"
                data-status={item.status}
              >
                <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
                  <Icon
                    name={resolveTraceIcon(item.status)}
                    size={13}
                    className={
                      item.status === "running" ? "agent-spin-icon" : undefined
                    }
                  />
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div className="truncate" style={{ fontWeight: 600 }}>
                      {item.toolName}
                    </div>
                    {item.summary && (
                      <div
                        className="text-muted truncate"
                        style={{ fontSize: 10 }}
                      >
                        {item.summary}
                      </div>
                    )}
                  </div>
                </div>
                <div className="row" style={{ gap: 6, flexShrink: 0 }}>
                  {item.durationMs > 0 && (
                    <span className="text-muted" style={{ fontSize: 10 }}>
                      {item.durationMs}ms
                    </span>
                  )}
                  {hasApproval ? (
                    <button
                      type="button"
                      className="agent-approval-gate-btn"
                      onClick={() => {
                        if (item.approvalId) onFocusApproval(item.approvalId);
                      }}
                    >
                      {t("agentCopilot.toolTracePendingApproval")}
                    </button>
                  ) : item.draftId ? (
                    <button
                      type="button"
                      className="btn btn-secondary btn-sm"
                      style={{ height: 20, padding: "0 6px", fontSize: 10 }}
                      onClick={() => onOpenDraft(item.draftId!)}
                    >
                      {t("agentCopilot.toolTraceOpenDraft")}
                    </button>
                  ) : (
                    <span className="text-muted" style={{ fontSize: 10 }}>
                      {statusText(item.status)}
                    </span>
                  )}
                </div>
              </div>
            );
          })}
        </div>
      </AgentCollapsePanel>
    </div>
  );
}
