import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isMacClient, usesNativeWindowFrame } from "../../utils/platform";
import { BrandLogo } from "../common/BrandLogo";
import { CalendarCountdown } from "../calendar/CalendarCountdown";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { TopBarAgentToggle, TopBarMcpLiveChip } from "./TopBarAgentControls";
import { TopBarSyncChip } from "./TopBarSyncChip";
import { TopBarUpdateChip } from "./TopBarUpdateChip";
import { TopBarSearch } from "./TopBarSearch";
import { WindowControls, handleDragRegionDoubleClick } from "./WindowControls";

export function TopBar() {
  const { viewport, workspace, updateStore } = useApp();
  const { t } = useI18n();
  const { settings } = workspace;
  const isCompact = viewport === "compact";
  const isLaptop = viewport === "laptop";
  const isMac = isMacClient(updateStore.buildInfo.platform);
  const nativeFrame = usesNativeWindowFrame(updateStore.buildInfo.platform);

  const updateDotTone =
    updateStore.flowState === "ready" || updateStore.flowState === "installing"
      ? "ready"
      : "accent";

  return (
    <header
      className="topbar"
      data-has-update={updateStore.chipVisible ? "true" : undefined}
      onDoubleClick={handleDragRegionDoubleClick}
    >
      <div className="topbar-left">
        <button
          type="button"
          className="topbar-brand-btn"
          onClick={() => workspace.setScreen("mail")}
          aria-label={t("topbar.backToInbox")}
        >
          <BrandLogo size={28} showWordmark />
        </button>

        <TopBarSyncChip />
        <TopBarMcpLiveChip />
        {!isCompact && <CalendarCountdown />}
      </div>

      <TopBarSearch isMac={isMac} />

      <div className="topbar-right">
        <TopBarUpdateChip />
        <TopBarAgentToggle isMac={isMac} />

        {!isCompact && (
          <Tooltip label={t("topbar.switchLanguage")}>
            <button
              type="button"
              className="btn btn-secondary topbar-lang-btn"
              onClick={() =>
                workspace.updateSettings({
                  language: settings.language === "zh-CN" ? "en-US" : "zh-CN",
                })
              }
            >
              <Icon name="globe" size={14} />
              <span>
                {settings.language === "zh-CN"
                  ? isLaptop
                    ? t("topbar.langLabelShortZh")
                    : t("topbar.langLabelFullZh")
                  : isLaptop
                    ? t("topbar.langLabelShortEn")
                    : t("topbar.langLabelFullEn")}
              </span>
              {!isLaptop && <Icon name="chevronDown" size={12} />}
            </button>
          </Tooltip>
        )}

        <div
          className="theme-segmented"
          role="group"
          aria-label={t("topbar.themeGroup")}
        >
          <span className="theme-seg-indicator" aria-hidden="true" />
          <Tooltip label={t("topbar.toggleTheme")}>
            <button
              type="button"
              className="theme-seg-btn"
              data-seg-theme="light"
              onClick={workspace.toggleTheme}
              aria-label={t("topbar.lightMode")}
            >
              <Icon name="sun" size={14} />
            </button>
          </Tooltip>
          <Tooltip label={t("topbar.toggleTheme")}>
            <button
              type="button"
              className="theme-seg-btn"
              data-seg-theme="dark"
              onClick={workspace.toggleTheme}
              aria-label={t("topbar.darkMode")}
            >
              <Icon name="moon" size={14} />
            </button>
          </Tooltip>
        </div>

        <Tooltip label={t("topbar.settingsTooltip")} shortcut="Ctrl+,">
          <button
            type="button"
            className="icon-btn icon-btn-bordered topbar-settings-btn"
            onClick={() => {
              const goAbout =
                updateStore.chipVisible &&
                typeof window !== "undefined" &&
                window.innerWidth < 860;
              workspace.setOverlay({
                type: "settings",
                tab: goAbout ? "about" : "general",
              });
            }}
            aria-label={t("topbar.openSettings")}
          >
            <Icon name="settings" size={15} />
            {updateStore.chipVisible && (
              <span
                className="topbar-settings-update-dot"
                data-tone={updateDotTone}
                aria-hidden="true"
              />
            )}
          </button>
        </Tooltip>

        {!nativeFrame && <WindowControls />}
      </div>
    </header>
  );
}
