import { SettingDescription } from "./SettingDescription";
import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { profileApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import {
  clearTrustedDomains,
  listTrustedDomains,
} from "../mail/reader/externalLinkGuard";
import { SwitchRow } from "./SwitchRow";

export function PrivacyTab({ openOtp }: { openOtp: () => void }) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const s = workspace.settings;
  const [savingImagePolicy, setSavingImagePolicy] = useState(false);
  const [, setTrustedVersion] = useState(0);
  const trustedDomains = listTrustedDomains(workspace.activeProfileId);
  const otpStatus = !s.otpExtractEnabled
    ? "disabled"
    : s.otpEngine === "local"
      ? "localSource"
      : !s.otpCloudflareTokenMasked
        ? "cloudPending"
        : s.otpCloudflareEndpoint
          ? "gatewayMode"
          : "zeroRetention";

  const handleClearTrusted = () => {
    clearTrustedDomains(workspace.activeProfileId);
    setTrustedVersion((v) => v + 1);
    toastStore.pushToast({
      tone: "info",
      title: t("externalLink.settingsClearedToast"),
    });
  };

  async function saveImagePolicy(blockRemoteImages: boolean) {
    const profileId = workspace.activeProfileId;
    setSavingImagePolicy(true);
    try {
      // 先持久化再刷新阅读器，否则正文可能按旧策略从后端取回。
      const saved = await profileApi.updateAppSettings(profileId, {
        blockRemoteImages,
      });
      workspace.applySettingsFromBackend(
        { blockRemoteImages: saved.blockRemoteImages },
        profileId,
      );
    } catch {
      toastStore.pushToast({
        tone: "danger",
        title: t("settings.privacySaveImageFailed"),
      });
    } finally {
      setSavingImagePolicy(false);
    }
  }

  return (
    <>
      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.privacySection")}
        </h3>
        <div className="settings-row">
          <SettingDescription heading={t("otp.title")} />
          <Button variant="secondary" size="sm" onClick={openOtp}>
            {t(`otp.${otpStatus}`)}
          </Button>
        </div>
        <SwitchRow
          heading={t("settings.privacyBlockRemoteTitle")}
          desc={t("settings.privacyBlockRemoteDesc")}
          checked={s.blockRemoteImages}
          disabled={savingImagePolicy}
          onChange={(v) => void saveImagePolicy(v)}
        />
        <SwitchRow
          heading={t("settings.privacyPhishingTitle")}
          desc={t("settings.privacyPhishingDesc")}
          checked={s.phishingCheckEnabled}
          onChange={(v) =>
            workspace.updateSettings({ phishingCheckEnabled: v })
          }
        />
        <SwitchRow
          heading={t("settings.privacyEncryptionTitle")}
          desc={t("settings.privacyEncryptionDesc")}
          checked={s.localEncryptionEnabled}
          onChange={(v) =>
            workspace.updateSettings({ localEncryptionEnabled: v })
          }
        />
        <div className="settings-row">
          <SettingDescription
            heading={t("externalLink.settingsTitle")}
            desc={
              trustedDomains.length > 0
                ? t("externalLink.settingsCountDesc", {
                    count: trustedDomains.length,
                  })
                : t("externalLink.settingsEmptyDesc")
            }
          />
          {trustedDomains.length > 0 && (
            <Button variant="secondary" size="sm" onClick={handleClearTrusted}>
              {t("externalLink.settingsClearBtn")}
            </Button>
          )}
        </div>
      </div>

      <div className="settings-card">
        <h3 className="settings-section-title">
          {t("settings.privacyLocalHeading")}
        </h3>
        <div className="settings-row settings-danger">
          <SettingDescription
            heading={t("settings.privacyWipeTitle")}
            desc={t("settings.privacyWipeDesc")}
          />
          <Button
            variant="destructive"
            size="sm"
            onClick={() =>
              workspace.setOverlay({
                type: "danger-confirm",
                kind: "wipe-local-data",
              })
            }
          >
            {t("settings.privacyWipeBtn")}
          </Button>
        </div>
      </div>
    </>
  );
}
