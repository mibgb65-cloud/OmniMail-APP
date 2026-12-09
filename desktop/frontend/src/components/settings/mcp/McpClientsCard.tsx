import { useEffect, useState } from "react";
import { formatUnixTimestamp, useI18n } from "../../../i18n";
import { buildKeySetupExample } from "../../../services/mcpSnippets";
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
  const { mcpStore, toastStore } = useApp();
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
      k.scopes.includes("read_folders") && t("mcp.permFolders"),
      t("mcp.lastUsedRow", { time: formatLastUsed(k.lastUsedAt) }),
    ]
      .filter(Boolean)
      .join(" · ");
  };
  const handleCopySnippet = async (k: McpClientKey) => {
    const snippet = buildKeySetupExample(k, mcpStore.status.endpointUrl);
    await navigator.clipboard?.writeText(snippet.json).catch(() => undefined);
    toastStore.pushToast({
      tone: "info",
      title: t(
        k.transport === "api"
          ? "mcp.copiedApiExample"
          : "mcp.copiedSnippetToast",
      ),
    });
  };
  return (
    <div className="settings-card mcp-clients-card">
      <div className="mcp-card-head">
        <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
          <strong className="mcp-card-title">
            {t("mcp.clientsSectionTitle")}
          </strong>
          <span className="mcp-mono-pill">
            {t("mcp.clientsCountBadge", { count: mcpStore.keys.length })}
          </span>
        </div>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          onClick={() => mcpStore.setKeyModalMode({ open: true })}
        >
          {t("mcp.newKeyPrimaryBtn")}
        </button>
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
                  <button
                    type="button"
                    className="mcp-row-btn is-strong"
                    onClick={() => void handleCopySnippet(k)}
                  >
                    {t(
                      k.transport === "api"
                        ? "mcp.copyApiExample"
                        : "mcp.copyConfigBtn",
                    )}
                  </button>
                  <button
                    type="button"
                    className="mcp-row-btn"
                    onClick={() =>
                      mcpStore.setKeyModalMode({ open: true, editing: k })
                    }
                  >
                    {t("mcp.editKeyBtn")}
                  </button>
                  {confirming ? (
                    <>
                      <button
                        type="button"
                        className="mcp-row-btn is-danger"
                        onClick={() => {
                          setConfirmRevokeId(null);
                          void mcpStore.revokeKey(k);
                        }}
                      >
                        {t("mcp.confirmRevokeBtn")}
                      </button>
                      <button
                        type="button"
                        className="mcp-row-btn"
                        onClick={() => setConfirmRevokeId(null)}
                      >
                        {t("mcp.cancelBtn")}
                      </button>
                    </>
                  ) : (
                    <button
                      type="button"
                      className="mcp-row-btn is-quiet-danger"
                      onClick={() => setConfirmRevokeId(k.id)}
                    >
                      {t("mcp.revokeBtn")}
                    </button>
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
