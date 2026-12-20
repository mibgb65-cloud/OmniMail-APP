import { Button } from "../ui/button";
import { SetLaunchAtLogin } from "../../../bindings/omnimail/desktopservice";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import { AppearanceCard } from "./AppearanceCard";
import { SettingsGroup } from "./SettingsGroup";
import { SettingDescription } from "./SettingDescription";
import { SwitchRow } from "./SwitchRow";

export function GeneralTab() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const s = workspace.settings;

  return (
    <>
      <AppearanceCard />

      <SettingsGroup
        title={t("settings.desktopIntegrationSection")}
        icon="bell"
        summary={t(
          s.showDesktopNotifications
            ? "settings.notificationsOn"
            : "settings.notificationsOff",
        )}
      >
        <SwitchRow
          heading={t("settings.launchAtStartupTitle")}
          checked={s.launchAtStartup}
          onChange={(v) => {
            workspace.updateSettings({ launchAtStartup: v });
            if (isWailsDesktop()) {
              void SetLaunchAtLogin(v, Boolean(s.silentStartToTray));
            }
          }}
        />
        {s.launchAtStartup && (
          <SwitchRow
            heading={t("settings.silentTrayTitle")}
            checked={Boolean(s.silentStartToTray)}
            onChange={(v) => {
              workspace.updateSettings({ silentStartToTray: v });
              if (isWailsDesktop()) {
                void SetLaunchAtLogin(s.launchAtStartup, v);
              }
            }}
          />
        )}
        <SwitchRow
          heading={t("settings.closeToTrayTitle")}
          checked={s.closeToTray}
          onChange={(v) => workspace.updateSettings({ closeToTray: v })}
        />
        <SwitchRow
          heading={t("settings.desktopNotifyTitle")}
          checked={s.showDesktopNotifications}
          onChange={(v) =>
            workspace.updateSettings({ showDesktopNotifications: v })
          }
        />
        <div className="settings-row">
          <SettingDescription heading={t("settings.trayAndOnboardingTitle")} />
          <div className="settings-actions">
            <Button
              variant="secondary"
              size="sm"
              onClick={() =>
                workspace.setOverlay({ type: "desktop-extras", tab: "tray" })
              }
            >
              {t("settings.trayPreviewBtn")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => {
                workspace.setOverlay({ type: "none" });
                workspace.setScreen("onboarding");
              }}
            >
              {t("settings.onboardingPageBtn")}
            </Button>
          </div>
        </div>
      </SettingsGroup>
    </>
  );
}
