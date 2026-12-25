import { formatUnixTimestamp, useI18n } from "../../../i18n";
import type { McpClientKey } from "../../../types/mcp";
import { usePermissionCatalog } from "./catalog/PermissionCatalog";
import { grantedTools } from "./catalog/permissions";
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

export function McpClientDetails({
  client: k,
  nowMs,
}: {
  client: McpClientKey;
  nowMs: number;
}) {
  const { t, lang } = useI18n();
  const catalog = usePermissionCatalog();
  const tools = grantedTools(catalog, k);
  const formatLastUsed = (ts?: number) => {
    if (!ts || ts <= 0) return t("mcp.lastUsedNever");
    const mins = Math.floor(Math.max(0, nowMs - ts) / 60_000);
    if (mins < 1) return t("mcp.lastUsedJustNow");
    if (mins < 60) return t("mcp.lastUsedMinsAgo", { mins });
    return formatUnixTimestamp(ts, lang);
  };
  const resolveModeBadge = (k: McpClientKey) => {
    if (!k.scopes.includes("send_mail") || k.sendPolicy === "disabled") {
      if (
        k.scopes.some((scope) =>
          [
            "write_calendar",
            "ui_control",
            "propose_automation",
            "run_automation",
          ].includes(scope),
        )
      )
        return null;
      return {
        text: t(
          k.scopes.includes("write_draft")
            ? "mcp.modeBadgeDrafts"
            : "mcp.modeBadgeReadOnly",
        ),
        cls: "is-neutral",
      };
    }
    if (k.sendPolicy === "direct_controlled") {
      return {
        text: t("mcp.modeBadgeDirect", { limit: k.hourlySendLimit }),
        cls: "is-warning",
      };
    }
    return { text: t("mcp.modeBadgeApproval"), cls: "is-warning" };
  };

  const badge = resolveModeBadge(k);
  const title = formatClientDisplayTitle(k);
  const protocol = t(
    k.transport === "api" ? "mcp.transportApi" : "mcp.transportMcp",
  );
  return (
    <div className="mcp-client-meta">
      <div className="mcp-client-line1">
        <strong className="mcp-client-name">{title}</strong>
        <code className="mcp-token-prefix">{k.tokenPrefix}</code>
        {title.toLowerCase() !== protocol.toLowerCase() && (
          <span className="mcp-tag is-neutral">{protocol}</span>
        )}
        {badge && <span className={`mcp-tag ${badge.cls}`}>{badge.text}</span>}
        {k.scopes.includes("read_body") &&
          (k.allowOtpPlaintext && k.transport === "mcp" ? (
            <span className="mcp-tag is-warning">{t("access.otpEnabled")}</span>
          ) : (
            <span className="mcp-tag is-neutral">
              {t("mcp.summaryOtpRedacted")}
            </span>
          ))}
      </div>
      <div className="mcp-client-summary">
        {k.allAccounts
          ? t("access.scopeAll")
          : t("mcp.summaryLimitedAccounts", {
              count: k.allowedAccountIds.length,
            })}{" "}
        ·{" "}
        {k.lastUsedAt
          ? t("mcp.lastUsedRow", {
              time: formatLastUsed(k.lastUsedAt),
            })
          : t("mcp.lastUsedNever")}
        {catalog.length > 0 && (
          <>
            {" "}
            ·{" "}
            {t("access.scopeCount", {
              count: new Set(tools.map((tool) => tool.scope)).size,
            })}{" "}
            · {t("access.toolCount", { count: tools.length })}
          </>
        )}
      </div>
    </div>
  );
}
