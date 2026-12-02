import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isMacClient, usesNativeWindowFrame } from "../../utils/platform";
import { BrandLogo } from "../common/BrandLogo";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { TopBarSyncChip } from "./TopBarSyncChip";
import { TopBarUpdateChip } from "./TopBarUpdateChip";
import { WindowControls, handleDragRegionDoubleClick } from "./WindowControls";

export function TopBar() {
  const { viewport, workspace, mailStore, workBuddyStore, updateStore } =
    useApp();
  const { t } = useI18n();
  const { settings, screen } = workspace;
  const isCompact = viewport === "compact";
  const isLaptop = viewport === "laptop";
  const isWorkBuddy = screen === "workbuddy";
  const isMac = isMacClient(updateStore.buildInfo.platform);
  const nativeFrame = usesNativeWindowFrame(updateStore.buildInfo.platform);

  const searchPlaceholder =
    screen === "contacts"
      ? t("topbar.searchContactsPlaceholder")
      : isWorkBuddy
        ? t("topbar.searchWorkBuddyPlaceholder")
        : screen === "muse"
          ? t("topbar.searchMusePlaceholder")
          : t("topbar.searchMailPlaceholder");
  const activeQuery = isWorkBuddy
    ? workBuddyStore.searchQuery
    : mailStore.searchQuery;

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
      </div>

      <div className="topbar-search-wrap">
        <Icon name="search" size={14} />
        <input
          className="topbar-search-input"
          value={activeQuery}
          onChange={(e) => {
            if (isWorkBuddy) {
              workBuddyStore.setSearchQuery(e.target.value);
              return;
            }
            if (screen !== "mail") workspace.setScreen("mail");
            mailStore.setSearchQuery(e.target.value);
          }}
          placeholder={searchPlaceholder}
        />
        {activeQuery && (
          <button
            type="button"
            className="icon-btn topbar-mini-icon"
            onClick={() => {
              if (isWorkBuddy) workBuddyStore.setSearchQuery("");
              else mailStore.setSearchQuery("");
            }}
            aria-label={t("topbar.clearSearch")}
          >
            <Icon name="x" size={12} />
          </button>
        )}
        <Tooltip label={t("topbar.advancedSearch")}>
          <button
            type="button"
            className="icon-btn topbar-mini-icon"
            onClick={() => workspace.setOverlay({ type: "advanced-search" })}
            aria-label={t("topbar.advancedSearch")}
          >
            <Icon name="filter" size={13} />
          </button>
        </Tooltip>
        <Tooltip label={t("topbar.commandPalette")} shortcut="Ctrl+K">
          <button
            type="button"
            className="kbd topbar-kbd"
            onClick={() => workspace.setOverlay({ type: "command-palette" })}
          >
            {isMac ? "⌘K" : "Ctrl K"}
          </button>
        </Tooltip>
      </div>

      <div className="topbar-right">
        <TopBarUpdateChip />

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
