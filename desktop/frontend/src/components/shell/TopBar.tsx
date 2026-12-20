import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isMacClient, usesNativeWindowFrame } from "../../utils/platform";
import { BrandLogo } from "../common/BrandLogo";
import { CalendarCountdown } from "../calendar/CalendarCountdown";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { TopBarAgentToggle } from "./TopBarAgentControls";
import { TopBarImportChip } from "./TopBarImportChip";
import { TopBarSyncChip } from "./TopBarSyncChip";
import { TopBarUpdateChip } from "./TopBarUpdateChip";
import { TopBarSearch } from "./TopBarSearch";
import { WindowControls, handleDragRegionDoubleClick } from "./WindowControls";

import type { useSidebarLayout } from "./useSidebarLayout";

type TopBarProps = {
  sidebar: Pick<
    ReturnType<typeof useSidebarLayout>,
    "collapsed" | "toggleCollapsed"
  >;
};

export function TopBar({ sidebar }: TopBarProps) {
  const { viewport, workspace, updateStore, aiStore } = useApp();
  const { t } = useI18n();
  const isCompact = viewport === "compact";
  const isMac = isMacClient(updateStore.buildInfo.platform);
  const nativeFrame = usesNativeWindowFrame(updateStore.buildInfo.platform);

  const expanded = isCompact ? workspace.leftNavOpen : !sidebar.collapsed;
  const toggleLabel = t(expanded ? "sidebar.collapseTip" : "sidebar.expandTip");
  const toggle = () => {
    if (!isCompact) return sidebar.toggleCollapsed();
    if (!expanded) aiStore.setAiOpen(false);
    workspace.setLeftNavOpen(!expanded);
  };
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
        <Tooltip
          label={toggleLabel}
          shortcut={isCompact ? undefined : isMac ? "⌘B" : "Ctrl+B"}
        >
          <Button
            variant="plain"
            className="topbar-nav-toggle"
            aria-label={toggleLabel}
            aria-expanded={expanded}
            onClick={toggle}
          >
            <Icon name="sidebar" size={19} />
          </Button>
        </Tooltip>
        <Button
          variant="plain"
          className="topbar-brand-btn"
          onClick={() => workspace.setScreen("mail")}
          aria-label={t("topbar.backToInbox")}
        >
          <BrandLogo size={28} showWordmark />
        </Button>

        <TopBarSyncChip />
        <TopBarImportChip />
        {!isCompact && <CalendarCountdown />}
      </div>

      <TopBarSearch isMac={isMac} />

      <div className="topbar-right">
        <TopBarUpdateChip />
        <TopBarAgentToggle isMac={isMac} />

        {!isCompact && (
          <Tooltip
            label={`${t("topbar.switchLanguage")} · ${
              workspace.settings.language === "zh-CN"
                ? t("topbar.langLabelFullEn")
                : t("topbar.langLabelFullZh")
            }`}
          >
            <Button
              variant="plain"
              className="icon-btn icon-btn-bordered topbar-lang-btn"
              aria-label={t("topbar.switchLanguage")}
              onClick={() =>
                workspace.updateSettings({
                  language:
                    workspace.settings.language === "zh-CN" ? "en-US" : "zh-CN",
                })
              }
            >
              <Icon name="globe" size={15} />
            </Button>
          </Tooltip>
        )}

        <div
          className="theme-segmented"
          role="group"
          aria-label={t("topbar.themeGroup")}
        >
          <span className="theme-seg-indicator" aria-hidden="true" />
          <Tooltip label={t("topbar.toggleTheme")}>
            <Button
              variant="plain"
              className="theme-seg-btn"
              data-seg-theme="light"
              onClick={workspace.toggleTheme}
              aria-label={t("topbar.lightMode")}
            >
              <Icon name="sun" size={14} />
            </Button>
          </Tooltip>
          <Tooltip label={t("topbar.toggleTheme")}>
            <Button
              variant="plain"
              className="theme-seg-btn"
              data-seg-theme="dark"
              onClick={workspace.toggleTheme}
              aria-label={t("topbar.darkMode")}
            >
              <Icon name="moon" size={14} />
            </Button>
          </Tooltip>
        </div>

        <Tooltip label={t("topbar.settingsTooltip")} shortcut="Ctrl+,">
          <Button
            variant="iconOutline"
            className="topbar-settings-btn"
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
          </Button>
        </Tooltip>

        {!nativeFrame && <WindowControls />}
      </div>
    </header>
  );
}
