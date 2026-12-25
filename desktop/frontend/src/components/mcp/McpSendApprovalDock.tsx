import { Button } from "../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useValuePresence } from "../../state/usePresence";
import { Icon } from "../common/Icon";

import { formatApprovalCountdown } from "./approvalCountdown";
export { formatApprovalCountdown };

export function McpSendApprovalDock() {
  const { mcpStore, composeStore, connectStore } = useApp();
  const { t } = useI18n();
  const approvals = mcpStore.approvals;
  const [cursor, setCursor] = useState(0);
  const [nowMs, setNowMs] = useState(() => Date.now());
  const [busy, setBusy] = useState(false);

  const focusedIdx = mcpStore.focusedApprovalId
    ? approvals.findIndex((a) => a.id === mcpStore.focusedApprovalId)
    : -1;
  const activeIdx =
    focusedIdx >= 0
      ? focusedIdx
      : approvals.length === 0
        ? 0
        : Math.min(cursor, approvals.length - 1);
  const active = approvals[activeIdx] ?? null;
  const { rendered, closing } = useValuePresence(active, 180);

  useEffect(() => {
    if (!rendered) return;
    const timer = window.setInterval(() => {
      const cur = Date.now();
      setNowMs(cur);
      if (rendered.expiresAt <= cur) void mcpStore.refreshAll();
    }, 1000);
    return () => window.clearInterval(timer);
  }, [rendered, mcpStore]);

  if (!rendered) return null;

  const countdown = formatApprovalCountdown(rendered.expiresAt, nowMs);
  const hasCompose = Boolean(composeStore.draft?.minimized);
  const hasConnect = connectStore.tasks.length > 0;
  const dockOffset =
    hasCompose && hasConnect
      ? "both"
      : hasConnect
        ? "connect"
        : hasCompose
          ? "compose"
          : "none";

  const stepPage = (delta: number) => {
    mcpStore.setFocusedApprovalId("");
    setCursor((activeIdx + delta + approvals.length) % approvals.length);
  };

  const runAction = async (fn: () => Promise<void>) => {
    if (busy) return;
    setBusy(true);
    try {
      await fn();
    } finally {
      setBusy(false);
    }
  };

  return (
    <aside
      className="mcp-approval-dock floating-surface"
      data-offset={dockOffset}
      data-exiting={closing ? "true" : undefined}
      role="region"
      aria-live="polite"
      aria-label={t("mcp.dockRegionAria")}
    >
      <div className="mcp-approval-head">
        <div className="mcp-approval-title-group">
          <span className="mcp-approval-pulse" aria-hidden="true" />
          <strong>{t("mcp.dockTitle")}</strong>
          <span className="mcp-approval-client-pill">
            {rendered.clientName}
          </span>
        </div>
        <div className="row" style={{ gap: 6 }}>
          {approvals.length > 1 && (
            <div className="mcp-approval-pager">
              <Button
                variant="plain"
                className="mcp-pager-btn"
                aria-label={t("mcp.dockPrevAria")}
                onClick={() => stepPage(-1)}
              >
                <Icon name="chevronLeft" size={12} />
              </Button>
              <span className="mcp-pager-count">
                {activeIdx + 1} / {approvals.length}
              </span>
              <Button
                variant="plain"
                className="mcp-pager-btn"
                aria-label={t("mcp.dockNextAria")}
                onClick={() => stepPage(1)}
              >
                <Icon name="chevronRight" size={12} />
              </Button>
            </div>
          )}
          <span
            className={`mcp-approval-timer ${countdown.expired ? "is-expired" : ""}`}
          >
            {countdown.expired
              ? t("mcp.dockExpired")
              : t("mcp.dockRemaining", { time: countdown.clock })}
          </span>
        </div>
      </div>

      <div className="mcp-approval-envelope">
        <div className="mcp-envelope-row">
          <span className="mcp-envelope-label">{t("mcp.dockFromLabel")}</span>
          <code className="mcp-envelope-mono">{rendered.fromEmail}</code>
          {rendered.providerLabel && (
            <span className="mcp-provider-tag">{rendered.providerLabel}</span>
          )}
        </div>
        {(["to", "cc", "bcc"] as const).map((kind) =>
          rendered[kind]?.length ? (
            <div key={kind} className="mcp-envelope-row">
              <span className="mcp-envelope-label">
                {t(
                  kind === "to"
                    ? "mcp.dockToLabel"
                    : kind === "cc"
                      ? "compose.ccLabel"
                      : "compose.bccLabel",
                )}
              </span>
              <code className="mcp-envelope-mono">
                {rendered[kind].join(", ")}
              </code>
            </div>
          ) : null,
        )}
        <div className="mcp-envelope-row">
          <span className="mcp-envelope-label">
            {t("mcp.dockSubjectLabel")}
          </span>
          <strong className="mcp-envelope-subject">
            {rendered.subject || t("mcp.dockUntitled")}
          </strong>
        </div>
      </div>

      <div className="mcp-approval-preview-box">
        <p className="mcp-approval-preview-text">{rendered.bodyPreview}</p>
        <div className="mcp-approval-safety-line">
          {t("mcp.dockSafetyPass")}
        </div>
      </div>

      <div className="mcp-approval-actions">
        <Button
          variant="plain"
          className="mcp-dock-btn is-reject"
          disabled={busy}
          onClick={() =>
            void runAction(() => mcpStore.rejectRequest(rendered.id))
          }
        >
          {t("mcp.dockRejectBtn")}
        </Button>
        <div className="row" style={{ gap: 8 }}>
          <Button
            variant="plain"
            className="mcp-dock-btn is-secondary"
            disabled={busy || countdown.expired}
            onClick={() =>
              void runAction(() => mcpStore.openApprovalInCompose(rendered.id))
            }
          >
            {t("mcp.dockEditInComposeBtn")}
          </Button>
          <Button
            variant="plain"
            className="mcp-dock-btn is-approve"
            disabled={busy || countdown.expired}
            onClick={() =>
              void runAction(() => mcpStore.approveRequest(rendered.id))
            }
          >
            {t("mcp.dockApproveBtn")}
          </Button>
        </div>
      </div>
    </aside>
  );
}
