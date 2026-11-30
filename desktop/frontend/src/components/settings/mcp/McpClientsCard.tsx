import { useEffect, useState } from "react";
import { formatUnixTimestamp, useI18n } from "../../../i18n";
import { buildMcpClientSnippet } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey } from "../../../types/mcp";

export function McpClientsCard() {
  const { workspace, mcpStore, toastStore } = useApp();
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

  const formatScopeTag = (k: McpClientKey) => {
    if (k.scopes.includes("send_mail") && k.sendPolicy !== "disabled")
      return t("mcp.scopeFullMail");
    if (k.scopes.includes("write_draft")) return t("mcp.scopeReadWriteDraft");
    return t("mcp.scopeReadOnly");
  };

  const formatPolicyTag = (k: McpClientKey) => {
    if (k.sendPolicy === "disabled")
      return { text: t("mcp.policyDisabledTag"), cls: "is-neutral" };
    if (k.sendPolicy === "direct_controlled") {
      return {
        text: t("mcp.policyDirectTag", { limit: k.hourlySendLimit }),
        cls: "is-success",
      };
    }
    return { text: t("mcp.policyApprovalTag"), cls: "is-warning" };
  };

  const formatAccountsSummary = (ids: string[]) => {
    if (ids.length === 0) return t("mcp.allowedAccountsAll");
    const emails = ids
      .map((id) => workspace.accounts.find((a) => a.id === id)?.email ?? id)
      .join(", ");
    return t("mcp.allowedAccountsList", { emails });
  };

  const handleCopySnippet = async (k: McpClientKey) => {
    const snippet = buildMcpClientSnippet(
      k.preset,
      mcpStore.status.endpointUrl,
      k.tokenPrefix,
    );
    await navigator.clipboard?.writeText(snippet.json).catch(() => undefined);
    toastStore.pushToast({ tone: "info", title: t("mcp.copiedSnippetToast") });
  };

  return (
    <div className="mcp-section-card">
      <div className="mcp-section-head">
        <div className="row" style={{ gap: 8 }}>
          <strong className="mcp-card-title">
            {t("mcp.clientsSectionTitle")}
          </strong>
          <span className="mcp-mono-pill">{t("mcp.sha256Badge")}</span>
        </div>
        <span className="mcp-card-sub">{t("mcp.clientsSectionDesc")}</span>
      </div>

      {mcpStore.keys.length === 0 ? (
        <div className="mcp-empty-box">{t("mcp.emptyClientsHint")}</div>
      ) : (
        <div className="mcp-client-list">
          {mcpStore.keys.map((k) => {
            const pol = formatPolicyTag(k);
            const confirming = confirmRevokeId === k.id;
            return (
              <div key={k.id} className="mcp-client-row">
                <div className="mcp-client-meta">
                  <div className="mcp-client-line1">
                    <strong className="mcp-client-name">{k.name}</strong>
                    <code className="mcp-token-prefix">{k.tokenPrefix}</code>
                    <span className="mcp-client-time">
                      {t("mcp.lastUsedRow", {
                        time: formatLastUsed(k.lastUsedAt),
                      })}
                    </span>
                  </div>
                  <div className="mcp-client-line2">
                    <span className="mcp-tag is-accent">
                      {formatScopeTag(k)}
                    </span>
                    <span className={`mcp-tag ${pol.cls}`}>{pol.text}</span>
                    <span
                      className={`mcp-tag ${k.allowOtpPlaintext ? "is-warning" : "is-neutral"}`}
                    >
                      {k.allowOtpPlaintext
                        ? t("mcp.otpPlaintextTag")
                        : t("mcp.otpRedactedTag")}
                    </span>
                    <span className="mcp-client-accounts truncate">
                      {formatAccountsSummary(k.allowedAccountIds)}
                    </span>
                  </div>
                </div>

                <div className="mcp-client-actions">
                  <button
                    type="button"
                    className="mcp-row-btn is-strong"
                    onClick={() => void handleCopySnippet(k)}
                  >
                    {t("mcp.copyConfigBtn")}
                  </button>
                  <button
                    type="button"
                    className="mcp-row-btn"
                    onClick={() =>
                      mcpStore.setKeyModalMode({ open: true, editing: k })
                    }
                  >
                    {t("mcp.permissionsBtn")}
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
                      className="mcp-row-btn is-danger"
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
