import { SettingsGroup } from "./SettingsGroup";
import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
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
    const profileId = workspace.activeProfileId;
    // 代理变更需等待后端校验与持久化，不能沿用乐观且延迟的常规设置保存。
    const saved = await profileApi.updateAppSettings(profileId, patch);
    const proxy = {
      proxyMode: saved.proxyMode,
      proxyProtocol: saved.proxyProtocol,
      proxyAddress: saved.proxyAddress,
    };
    workspace.applySettingsFromBackend(proxy, profileId);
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
    <>
      <div className="settings-card">
        <div className="settings-row">
          <strong className="settings-section-title">
            {t("settings.syncStrategyHeading")}
          </strong>
          <Button size="sm" onClick={triggerSyncAll}>
            <Icon name="refresh" size={13} /> {t("settings.syncAllNowBtn")}
          </Button>
        </div>

        <div className="settings-row">
          <SettingDescription
            heading={t("settings.pollIntervalTitle")}
            desc={t("settings.pollIntervalDesc")}
          />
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
          <SettingDescription
            heading={t("settings.offlineWindowTitle")}
            desc={t("settings.offlineWindowDesc")}
          />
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

      <SettingsGroup
        title={t("settings.proxyGroup")}
        icon="globe"
        defaultOpen={focusProxy}
        summary={
          s.proxyMode === "system"
            ? t("settings.proxyInherit")
            : s.proxyMode === "off"
              ? t("settings.replyOff")
              : (s.proxyProtocol ?? "http").toUpperCase()
        }
      >
        <NetworkProxyCard
          key={workspace.activeProfileId}
          settings={s}
          focus={focusProxy}
          updateSettings={updateProxySettings}
        />
      </SettingsGroup>
      <SettingsGroup title={t("settings.historyGroup")} icon="clock">
        <FullHistorySyncCard />
      </SettingsGroup>

      <div className="settings-card">
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.syncDiagHeading")}
            desc={t("settings.syncDiagDesc")}
          />
          <div className="settings-actions">
            <Button
              variant="secondary"
              size="sm"
              onClick={() =>
                workspace.setOverlay({ type: "diagnostics", accountId: "" })
              }
            >
              {t("settings.openDiagModalBtn")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={exportingDiag}
              onClick={() => void handleExportDiagnostics()}
            >
              <Icon name="download" size={13} />{" "}
              {t("settings.exportDiagBundleBtn")}
            </Button>
          </div>
        </div>
      </div>
    </>
  );
}
