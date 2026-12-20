import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { SettingDescription } from "../SettingDescription";
import { SwitchRow } from "../SwitchRow";

export function McpStatusCard() {
  const { workspace, mcpStore, toastStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;
  const port = st.port || INITIAL_SETTINGS.mcpPort || 42891;
  const [customPort, setCustomPort] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const [portErr, setPortErr] = useState("");

  const portDraft = customPort ?? String(port);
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
    const targetPort = portValid
      ? parsedPort
      : st.port || INITIAL_SETTINGS.mcpPort;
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
    <div className="settings-card">
      <SwitchRow
        heading={t("mcp.enableTitle")}
        desc={t("mcp.enableDesc", { profile: activeProfileLabel })}
        checked={st.enabled}
        disabled={saving}
        onChange={(next) => void handleToggle(next)}
      />

      <div className="settings-row">
        <SettingDescription
          heading={t("mcp.endpointRowTitle")}
          desc={t("mcp.endpointRowDesc")}
        />
        <div className="mcp-endpoint-controls">
          <div className="mcp-endpoint-pill">
            <code className="mcp-endpoint-url">{st.endpointUrl}</code>
            <span className="mcp-endpoint-sep" aria-hidden="true" />
            <Button
              variant="plain"
              className="mcp-inline-copy-btn"
              onClick={() => void copyEndpoint()}
            >
              {t("mcp.copyEndpointBtn")}
            </Button>
          </div>

          <Label className="mcp-port-box">
            <span className="mcp-port-label">{t("mcp.portLabel")}</span>
            <Input
              variant="plain"
              type="text"
              inputMode="numeric"
              aria-label={t("mcp.portInputAria")}
              className="mcp-port-input"
              value={portDraft}
              placeholder={String(port)}
              onChange={(e) => {
                setCustomPort(e.target.value.replace(/[^\d]/g, "").slice(0, 5));
                if (portErr) setPortErr("");
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter" && portDirty) void handleSavePort();
              }}
            />
          </Label>

          {portDirty && (
            <Button
              variant="secondary"
              size="sm"
              disabled={saving}
              onClick={() => void handleSavePort()}
            >
              {t("mcp.savePortBtn")}
            </Button>
          )}

          {st.enabled && (
            <Button
              variant="plain"
              className={`mcp-pause-btn ${st.paused ? "is-resume" : ""}`}
              onClick={() => void mcpStore.togglePaused(!st.paused)}
            >
              {st.paused ? t("mcp.resumeReceiveBtn") : t("mcp.pauseReceiveBtn")}
            </Button>
          )}
        </div>
      </div>

      {conflictError && (
        <div className="mcp-port-error" role="alert">
          {conflictError}
        </div>
      )}
    </div>
  );
}
