import { ConnectionActions } from "./LocalConnectionActions";
import { Button } from "../../ui/button";
import { useEffect, useState } from "react";
import { formatUnixTimestamp, useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey } from "../../../types/mcp";

const DEFAULT_PRESET_LABELS = new Set([
  "claude code",
  "deepseek harness",
  "deepseek",
  "codex",
  "cursor",
  "openclaw",
  "generic",
  "自定义",
  "custom",
  "mcp client",
]);
function formatClientDisplayTitle(k: McpClientKey): string {
  const peer = k.detectedClient?.trim();
  const label = k.name.trim();
  if (!peer) return label;
  const lowerLabel = label.toLowerCase();
  if (
    DEFAULT_PRESET_LABELS.has(lowerLabel) ||
    lowerLabel === peer.toLowerCase()
  ) {
    return peer;
  }
  return `${peer} · ${label}`;
}
export function McpClientsCard() {
  const { mcpStore } = useApp();
  const { t, lang } = useI18n();
  const [confirmRevokeId, setConfirmRevokeId] = useState<string | null>(null);
  const [nowMs, setNowMs] = useState(() => Date.now());
  useEffect(() => {
    const id = window.setInterval(() => setNowMs(Date.now()), 30_000);
    return () => window.clearInterval(id);
  }, []);
  const formatLastUsed = (ts?: number) => {
    if (!ts || ts <= 0) return t("mcp.lastUsedNever");
    const mins = Math.floor(Math.max(0, nowMs - ts) / 60_000);
    if (mins < 1) return t("mcp.lastUsedJustNow");
    if (mins < 60) return t("mcp.lastUsedMinsAgo", { mins });
    return formatUnixTimestamp(ts, lang);
  };
  const resolveModeBadge = (k: McpClientKey) => {
    if (!k.scopes.includes("send_mail") || k.sendPolicy === "disabled") {
      return k.scopes.includes("write_draft")
        ? { text: t("mcp.modeBadgeDrafts"), cls: "is-neutral" }
        : { text: t("mcp.modeBadgeReadOnly"), cls: "is-neutral" };
    }
    if (k.sendPolicy === "direct_controlled") {
      return {
        text: t("mcp.modeBadgeDirect", { limit: k.hourlySendLimit }),
        cls: "is-accent",
      };
    }
    return { text: t("mcp.modeBadgeApproval"), cls: "is-warning" };
  };
  const buildSummaryLine = (k: McpClientKey) => {
    return [
      k.allAccounts
        ? t("mcp.allAccountsExplicit")
        : t("mcp.summaryLimitedAccounts", {
            count: k.allowedAccountIds.length,
          }),
      k.scopes.includes("read_meta") && t("mcp.permMetadata"),
      k.scopes.includes("read_body") && t("mcp.permBody"),
      k.scopes.includes("read_contacts") && t("mcp.permContacts"),
      k.scopes.includes("read_attachments") && t("mcp.permAttachments"),
      k.scopes.includes("read_knowledge") && t("mcp.permKnowledge"),
      k.scopes.includes("read_business") && t("mcp.permBusiness"),
      k.scopes.includes("propose_automation") && t("codexUi.proposeAutomation"),
      k.scopes.includes("read_folders") && t("mcp.permFolders"),
      t("mcp.lastUsedRow", { time: formatLastUsed(k.lastUsedAt) }),
    ]
      .filter(Boolean)
      .join(" · ");
  };
  return (
    <div className="settings-card mcp-clients-card">
      <div className="settings-row">
        <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
          <strong className="settings-section-title">
            {t("mcp.clientsSectionTitle")}
          </strong>
          <span className="mcp-mono-pill">
            {t("mcp.clientsCountBadge", { count: mcpStore.keys.length })}
          </span>
        </div>
        <Button
          size="sm"
          onClick={() => mcpStore.setKeyModalMode({ open: true })}
        >
          {t("mcp.newKeyPrimaryBtn")}
        </Button>
      </div>

      {mcpStore.keys.length === 0 ? (
        <div className="mcp-empty-box">{t("mcp.emptyClientsHint")}</div>
      ) : (
        <div className="mcp-client-list">
          {mcpStore.keys.map((k) => {
            const badge = resolveModeBadge(k);
            const confirming = confirmRevokeId === k.id;
            return (
              <div key={k.id} className="mcp-client-row">
                <div className="mcp-client-meta">
                  <div className="mcp-client-line1">
                    <strong className="mcp-client-name">
                      {formatClientDisplayTitle(k)}
                    </strong>
                    <code className="mcp-token-prefix">{k.tokenPrefix}</code>
                    <span className="mcp-tag is-neutral">
                      {t(
                        k.transport === "api"
                          ? "mcp.transportApi"
                          : "mcp.transportMcp",
                      )}
                    </span>
                    <span className={`mcp-tag ${badge.cls}`}>{badge.text}</span>
                  </div>
                  <div className="mcp-client-summary truncate">
                    {buildSummaryLine(k)}
                  </div>
                </div>

                <div className="mcp-client-actions">
                  <ConnectionActions client={k} />
                  <Button
                    variant="plain"
                    className="mcp-row-btn"
                    onClick={() =>
                      mcpStore.setKeyModalMode({ open: true, editing: k })
                    }
                  >
                    {t("mcp.editKeyBtn")}
                  </Button>
                  {confirming ? (
                    <>
                      <Button
                        variant="plain"
                        className="mcp-row-btn is-danger"
                        onClick={() => {
                          setConfirmRevokeId(null);
                          void mcpStore.revokeKey(k);
                        }}
                      >
                        {t("mcp.confirmRevokeBtn")}
                      </Button>
                      <Button
                        variant="plain"
                        className="mcp-row-btn"
                        onClick={() => setConfirmRevokeId(null)}
                      >
                        {t("mcp.cancelBtn")}
                      </Button>
                    </>
                  ) : (
                    <Button
                      variant="plain"
                      className="mcp-row-btn is-quiet-danger"
                      onClick={() => setConfirmRevokeId(k.id)}
                    >
                      {t("mcp.revokeBtn")}
                    </Button>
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
