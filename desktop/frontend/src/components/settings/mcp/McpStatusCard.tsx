import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { ToggleSwitch } from "../../common/ModalShell";

export function McpStatusCard() {
  const { workspace, mcpStore, toastStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;
  const [customPort, setCustomPort] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [portErr, setPortErr] = useState("");

  const portDraft = customPort ?? String(st.port || 42891);
  const parsedPort = Number(portDraft.trim());
  const portValid =
    Number.isInteger(parsedPort) && parsedPort >= 1024 && parsedPort <= 65535;
  const portDirty = customPort !== null && portValid && parsedPort !== st.port;

  const activeProfileLabel =
    st.activeProfileName ||
    workspace.profiles.find((p) => p.id === workspace.activeProfileId)?.name ||
    workspace.activeProfileId;

  const handleToggle = async (next: boolean) => {
    setSaving(true);
    setPortErr("");
    const targetPort = portValid ? parsedPort : st.port || 42891;
    const res = await mcpStore.updateServerConfig(next, targetPort);
    if (!res.ok) setPortErr(res.error.message);
    else setCustomPort(null);
    setSaving(false);
  };

  const handleSavePort = async () => {
    if (!portValid) {
      setPortErr(parseBackendError("ERR_INVALID_INPUT:").message);
      return;
    }
    setSaving(true);
    setPortErr("");
    const res = await mcpStore.updateServerConfig(st.enabled, parsedPort);
    if (!res.ok) setPortErr(res.error.message);
    else setCustomPort(null);
    setSaving(false);
  };

  const copyEndpoint = async () => {
    await navigator.clipboard?.writeText(st.endpointUrl).catch(() => undefined);
    toastStore.pushToast({ tone: "info", title: t("mcp.copiedEndpointToast") });
  };

  const conflictError =
    portErr || (st.lastError ? parseBackendError(st.lastError).message : "");

  return (
    <div className="mcp-status-card">
      <div className="mcp-status-top">
        <div className="mcp-status-switch-wrap">
          <ToggleSwitch
            checked={st.enabled}
            ariaLabel={t("mcp.enableSwitchAria")}
            onChange={(next) => {
              if (!saving) void handleToggle(next);
            }}
          />
          <div>
            <div className="mcp-card-title">{t("mcp.enableTitle")}</div>
            <div className="mcp-card-sub">
              {t("mcp.enableDesc", { profile: activeProfileLabel })}
            </div>
          </div>
        </div>

        <div className="mcp-endpoint-controls">
          <label className="mcp-port-box">
            <span className="mcp-port-label">{t("mcp.portLabel")}</span>
            <input
              type="text"
              inputMode="numeric"
              aria-label={t("mcp.portInputAria")}
              className="mcp-port-input"
              value={portDraft}
              onChange={(e) => {
                setCustomPort(e.target.value.replace(/[^\d]/g, "").slice(0, 5));
                if (portErr) setPortErr("");
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter" && portDirty) void handleSavePort();
              }}
            />
          </label>
          {portDirty && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={saving}
              onClick={() => void handleSavePort()}
            >
              {t("mcp.savePortBtn")}
            </button>
          )}
          <div className="mcp-endpoint-pill">
            <code className="mcp-endpoint-url">{st.endpointUrl}</code>
            <button
              type="button"
              className="mcp-inline-copy-btn"
              onClick={() => void copyEndpoint()}
            >
              {t("mcp.copyEndpointBtn")}
            </button>
          </div>
        </div>
      </div>

      {conflictError && (
        <div className="mcp-port-error" role="alert">
          {conflictError}
        </div>
      )}

      <div className="mcp-stats-row">
        <div className="mcp-stat-chip">
          <span>{t("mcp.statActiveClients")}</span>
          <strong>{st.activeClientCount}</strong>
        </div>
        <div className="mcp-stat-chip">
          <span>{t("mcp.statTodayCalls")}</span>
          <strong>{st.todayCallCount}</strong>
        </div>
        <div className="mcp-stat-chip is-warning">
          <span>{t("mcp.statPendingApprovals")}</span>
          <strong>{st.pendingApprovalCount}</strong>
        </div>
        <div className="mcp-stat-chip is-danger">
          <span>{t("mcp.statHardBlocked")}</span>
          <strong>{st.hardBlockedTodayCount}</strong>
        </div>
        <div className="mcp-isolation-note">{t("mcp.isolationFootnote")}</div>
      </div>
    </div>
  );
}
