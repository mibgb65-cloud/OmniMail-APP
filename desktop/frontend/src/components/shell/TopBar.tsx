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
import { TopBarSendProgress } from "./TopBarSendProgress";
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
          className="topbar-brand-btn topbar-pill"
          onClick={() => workspace.setScreen("mail")}
          aria-label={t("topbar.backToInbox")}
        >
          <BrandLogo size={30} planeOnly />
        </Button>

        <TopBarSendProgress />
        <TopBarSyncChip />
        <TopBarImportChip />
        {!isCompact && <CalendarCountdown />}
      </div>

      <TopBarSearch isMac={isMac} />

      <div className="topbar-right">
        <TopBarUpdateChip />
        <TopBarAgentToggle isMac={isMac} />

        {!nativeFrame && <WindowControls />}
      </div>
    </header>
  );
}
