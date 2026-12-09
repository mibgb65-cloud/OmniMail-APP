import { useState } from "react";
import { useI18n } from "../../i18n";
import { diagnosticApi, parseBackendError } from "../../services/backendClient";
import { profileApi } from "../../services/profileApi";
import { useApp } from "../../state/AppContext";
import type { OfflineRetentionDays, ProxySettings } from "../../types/settings";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { FullHistorySyncCard } from "./FullHistorySyncCard";
import { NetworkProxyCard } from "./NetworkProxyCard";

export function SyncTab({ focusProxy }: { focusProxy?: boolean }) {
  const { workspace, triggerSyncAll, toastStore } = useApp();
  const { t } = useI18n();
  const [exportingDiag, setExportingDiag] = useState(false);
  const s = workspace.settings;
  const updateProxySettings = async (patch: ProxySettings) => {
    // 代理变更需等待后端校验与持久化，不能沿用乐观且延迟的常规设置保存。
    const saved = await profileApi.updateAppSettings(patch);
    const proxy = {
      proxyMode: saved.proxyMode,
      proxyProtocol: saved.proxyProtocol,
      proxyAddress: saved.proxyAddress,
    };
    workspace.applySettingsFromBackend(proxy);
    toastStore.pushToast({ tone: "success", title: t("networkProxy.saved") });
    return proxy;
  };

  const handleExportDiagnostics = async () => {
    if (exportingDiag) return;
    setExportingDiag(true);
    try {
      const saved = await diagnosticApi.exportDiagnosticBundle();
      if (!saved) return;
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.exportedDiagBundle"),
        detail: saved,
      });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("toasts.exportDiagBundleFailed"),
        detail: parseBackendError(err).message,
      });
    } finally {
      setExportingDiag(false);
    }
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 14 }}>
      <NetworkProxyCard
        key={workspace.activeProfileId}
        settings={s}
        focus={focusProxy}
        updateSettings={updateProxySettings}
      />
      <div className="settings-card">
        <div className="row-between">
          <strong style={{ fontSize: 14 }}>
            {t("settings.syncStrategyHeading")}
          </strong>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            onClick={triggerSyncAll}
          >
            <Icon name="refresh" size={13} /> {t("settings.syncAllNowBtn")}
          </button>
        </div>

        <div className="settings-row">
          <div>
            <div style={{ fontSize: 13, fontWeight: 600 }}>
              {t("settings.pollIntervalTitle")}
            </div>
            <div className="text-xs text-muted">
              {t("settings.pollIntervalDesc")}
            </div>
          </div>
          <CustomSelect
            value={s.syncIntervalMinutes}
            ariaLabel={t("settings.pollIntervalTitle")}
            options={[
              { value: 1, label: t("settings.every1Min") },
              {
                value: 5,
                label: t("settings.every5Min"),
                hint: t("settings.recommendedHint"),
              },
              { value: 15, label: t("settings.every15Min") },
              { value: 30, label: t("settings.every30Min") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({ syncIntervalMinutes: Number(val) })
            }
          />
        </div>

        <div className="settings-row">
          <div>
            <div style={{ fontSize: 13, fontWeight: 600 }}>
              {t("settings.offlineWindowTitle")}
            </div>
            <div className="text-xs text-muted">
              {t("settings.offlineWindowDesc")}
            </div>
          </div>
          <CustomSelect
            value={s.offlineRetentionDays}
            ariaLabel={t("settings.offlineWindowTitle")}
            options={[
              { value: 30, label: t("settings.last30Days") },
              {
                value: 90,
                label: t("settings.last90Days"),
                hint: t("settings.recommendedHint"),
              },
              { value: 180, label: t("settings.last180Days") },
              { value: 365, label: t("fullSync.last365Days") },
              { value: 0, label: t("fullSync.allHistoryOption") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({
                offlineRetentionDays: Number(val) as OfflineRetentionDays,
              })
            }
          />
        </div>
      </div>

      <FullHistorySyncCard />

      <div className="settings-card">
        <div
          className="settings-row"
          style={{ borderTop: "none", paddingTop: 0 }}
        >
          <div>
            <div style={{ fontSize: 13, fontWeight: 600 }}>
              {t("settings.syncDiagHeading")}
            </div>
            <div className="text-xs text-muted">
              {t("settings.syncDiagDesc")}
            </div>
          </div>
          <div className="row" style={{ gap: 8, flexShrink: 0 }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() =>
                workspace.setOverlay({ type: "diagnostics", accountId: "" })
              }
            >
              {t("settings.openDiagModalBtn")}
            </button>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              disabled={exportingDiag}
              onClick={() => void handleExportDiagnostics()}
            >
              <Icon name="download" size={13} />{" "}
              {t("settings.exportDiagBundleBtn")}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
