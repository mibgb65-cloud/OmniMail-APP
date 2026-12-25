import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import {
  diagnosticApi,
  parseBackendError,
  type StorageBreakdown,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { formatBytes, isWailsDesktop } from "../../state/storageHelpers";
import { CustomSelect } from "../common/CustomSelect";
import { StorageUsage } from "./StorageUsage";
import { SettingsSection } from "./SettingsGroup";
import { StorageImportCard } from "./StorageImportCard";

export function StorageTab() {
  const { workspace, desktopBridge, toastStore } = useApp();
  const { t } = useI18n();
  const { storage } = desktopBridge;
  const [breakdown, setBreakdown] = useState<StorageBreakdown | null>(null);

  useEffect(() => {
    if (!isWailsDesktop()) return;
    let active = true;
    void diagnosticApi
      .getStorageBreakdown()
      .then((res) => {
        if (active && res) setBreakdown(res);
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);

  const totalBytes =
    breakdown?.totalUsedBytes ??
    workspace.accounts.reduce((sum, a) => sum + a.storageMb * 1024 * 1024, 0);

  const handleClearCache = () => {
    void diagnosticApi
      .clearAttachmentCache()
      .then(async (freed) => {
        const fresh = await diagnosticApi.getStorageBreakdown();
        if (fresh) setBreakdown(fresh);
        await workspace.refreshProfilesAndAccounts();
        toastStore.pushToast({
          tone: "success",
          title: t("toasts.clearedAttCacheTitle", { size: formatBytes(freed) }),
          detail: t("toasts.clearedAttCacheDetail"),
        });
      })
      .catch((err) =>
        toastStore.pushToast({
          tone: "danger",
          title: t("toasts.clearAttCacheFailed"),
          detail: parseBackendError(err).message,
        }),
      );
  };

  return (
    <>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.storageDirHeading")}
        </h3>
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.storageDirTitle")}
            desc={t("settings.storageBootstrapSub", {
              free: formatBytes(breakdown?.diskFreeBytes ?? storage.freeBytes),
            })}
          />
          <div className="settings-actions">
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void desktopBridge.openDataDir()}
            >
              {t("settings.storageOpenDirBtn")}
            </Button>
            <Button
              size="sm"
              onClick={() => workspace.setOverlay({ type: "data-dir-migrate" })}
            >
              {t("settings.storageMigrateDirBtn")}
            </Button>
          </div>
        </div>
        <div className="storage-path-box selectable truncate">
          {breakdown?.profileDir || storage.dataDir}
        </div>
      </div>

      <SettingsSection title={t("settings.storageUsageHeading")}>
        <div className="settings-row">
          <SettingDescription heading={t("settings.storageCasTitle")} />
          <div className="settings-actions">
            <strong style={{ whiteSpace: "nowrap" }}>
              {formatBytes(totalBytes)}
            </strong>
            <Button variant="secondary" size="sm" onClick={handleClearCache}>
              {t("settings.storageClearCacheBtn")}
            </Button>
          </div>
        </div>

        <StorageUsage breakdown={breakdown} />
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.storageQuotaTitle")}
            desc={
              <>
                {t("mailWorkflow.cacheScope")}{" "}
                {workspace.settings.attachmentCacheLimitGb > 0 &&
                  t("settings.storageQuotaDesc")}
              </>
            }
          />
          <CustomSelect
            value={workspace.settings.attachmentCacheLimitGb}
            ariaLabel={t("settings.storageQuotaAria")}
            options={[
              { value: 1, label: "1 GB" },
              { value: 2, label: "2 GB", hint: t("settings.defaultHint") },
              { value: 5, label: "5 GB" },
              { value: 20, label: "20 GB" },
              { value: 100, label: "100 GB" },
              { value: 0, label: t("mailWorkflow.unlimited") },
            ]}
            onChange={(val) =>
              workspace.updateSettings({ attachmentCacheLimitGb: Number(val) })
            }
          />
        </div>
      </SettingsSection>
      <SettingsSection title={t("settings.storageTransferHeading")}>
        <StorageImportCard />
        <div className="settings-row">
          <SettingDescription
            heading={t("settings.storageBackupTitle")}
            desc={t("settings.storageBackupDesc")}
          />
          <Button
            variant="secondary"
            size="sm"
            onClick={() => workspace.setOverlay({ type: "backup-migration" })}
          >
            {t("settings.storageOpenBackupBtn")}
          </Button>
        </div>
      </SettingsSection>
    </>
  );
}
