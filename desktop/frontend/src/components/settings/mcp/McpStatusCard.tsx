import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { normalizeMcpEndpointUrl } from "../../../services/mcpSnippets";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { SwitchRow } from "../SwitchRow";

export function McpStatusCard() {
  const { workspace, mcpStore, toastStore } = useApp();
  const { t } = useI18n();
  const st = mcpStore.status;
  const [draft, setDraft] = useState<string>();
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const port = draft ?? String(st.port);
  const parsed = Number(port);
  const valid = /^\d{4,5}$/.test(port) && parsed >= 1024 && parsed <= 65535;
  const changed = parsed !== st.port;
  const profile =
    st.activeProfileName ||
    workspace.profiles.find((p) => p.id === workspace.activeProfileId)?.name ||
    workspace.activeProfileId;
  const endpoint = normalizeMcpEndpointUrl(st.port);
  const addresses = [
    [t("mcp.transportMcp"), endpoint],
    [t("mcp.transportApi"), endpoint.replace(/\/mcp$/, "/api/v1")],
  ];
  const update = async (enabled: boolean, nextPort: number) => {
    if (saving) return;
    setSaving(true);
    setError("");
    try {
      const result = await mcpStore.updateServerConfig(enabled, nextPort);
      if (!result.ok) setError(result.error.message);
      else if (nextPort === parsed) setDraft(undefined);
    } finally {
      setSaving(false);
    }
  };
  const pause = async () => {
    setSaving(true);
    try {
      await mcpStore.togglePaused(!st.paused);
    } finally {
      setSaving(false);
    }
  };
  const copy = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      toastStore.pushToast({
        tone: "success",
        title: t("mcp.copiedEndpointToast"),
      });
    } catch {
      toastStore.pushToast({
        tone: "warning",
        title: t("codexUi.clipboardError"),
      });
    }
  };
  const issue =
    error || (st.lastError ? parseBackendError(st.lastError).message : "");
  return (
    <>
      <section className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.mcpServiceHeading")}
        </h3>
        <SwitchRow
          heading={t("mcp.enableTitle")}
          desc={t("mcp.enableDesc", { profile })}
          checked={st.enabled}
          disabled={saving || st.profileLocked}
          onChange={(enabled) => void update(enabled, st.port)}
        />
        {st.enabled && (st.running || st.paused) && (
          <div className="settings-row">
            <span className="text-xs text-muted">
              {t(st.paused ? "mcp.pausedHint" : "mcp.pauseHint")}
            </span>
            <Button
              size="sm"
              variant="secondary"
              disabled={saving}
              onClick={() => void pause()}
            >
              {t(st.paused ? "mcp.resumeReceiveBtn" : "mcp.pauseReceiveBtn")}
            </Button>
          </div>
        )}
      </section>
      <section className="settings-card mcp-service-card">
        <div className="settings-section-head">
          <h3 className="settings-section-title">
            {t("mcp.endpointRowTitle")}
          </h3>
          <div className="settings-field-description text-xs">
            {t("mcp.endpointRowDesc")}
          </div>
        </div>
        {addresses.map(([name, url]) => (
          <div key={name} className="mcp-address-row">
            <span className="settings-field-title">{name}</span>
            <div className="mcp-endpoint-pill">
              <code className="selectable">{url}</code>
              <Button
                variant="ghost"
                size="sm"
                aria-label={t("mcp.copyAddress", { name })}
                onClick={() => void copy(url)}
              >
                {t("mcp.copyEndpointBtn")}
              </Button>
            </div>
          </div>
        ))}
        <div className="mcp-address-row">
          <Label htmlFor="mcp-port" className="settings-field-title">
            {t("mcp.portLabel")}
          </Label>
          <div className="mcp-port-controls">
            <Input
              id="mcp-port"
              inputMode="numeric"
              aria-label={t("mcp.portInputAria")}
              aria-invalid={!valid}
              disabled={saving}
              value={port}
              onChange={(e) => {
                setDraft(e.target.value);
                setError("");
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter" && valid && changed)
                  void update(st.enabled, parsed);
              }}
            />
            <Button
              variant="secondary"
              size="sm"
              disabled={saving || !valid || !changed}
              onClick={() => void update(st.enabled, parsed)}
            >
              {t("mcp.savePortBtn")}
            </Button>
            <span
              className={valid ? "text-xs text-muted" : "settings-form-error"}
              role={valid ? undefined : "alert"}
            >
              {t("mcp.portHint")}
            </span>
          </div>
        </div>
        {issue && (
          <div className="mcp-port-error" role="alert">
            {issue}
          </div>
        )}
      </section>
    </>
  );
}
