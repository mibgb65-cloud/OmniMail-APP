import { Tooltip } from "../common/Tooltip";
import { ArchiveUnreadDot } from "../folders/FolderUnreadDot";
import { ContactsNavEntry, type ContactsEntryProps } from "./ContactsNavEntry";
import { CalendarRailEntry } from "./CalendarRailEntry";
import { SpamTrashFolders } from "./SpamTrashFolders";
import { Button } from "../ui/button";
import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ProfileSwitcherCard } from "./ProfileSwitcherCard";
import { SidebarAccountsAndLabels } from "./SidebarAccountsAndLabels";
import {
  SidebarIconRail,
  countForFolder,
  getMainFolders,
} from "./SidebarIconRail";
import { SidebarResizeHandle } from "./SidebarResizeHandle";
import { useFolderReadMenu } from "./useFolderReadMenu";
import type { SidebarResizeProps } from "./useSidebarLayout";

interface SidebarProps extends ContactsEntryProps {
  collapsed?: boolean;
  resize?: SidebarResizeProps;
}

export function Sidebar({
  onContactView,
  collapsed = false,
  resize,
}: SidebarProps) {
  const menu = useFolderReadMenu();
  const { viewport, workspace, mailStore, composeStore } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId } = mailStore;
  const inMail = workspace.screen === "mail";
  const isChatMode = chatView?.viewMode === "chat";

  if (viewport === "compact" || collapsed) {
    return <SidebarIconRail onContactView={onContactView} />;
  }

  const folders = getMainFolders(t);
  const inboxCount = countForFolder(mails, "inbox", folderCounts);
  const openFolder = (id: typeof activeFolder) => {
    chatView?.setViewMode("list");
    workspace.setScreen("mail");
    mailStore.selectFolder(id);
  };

  return (
    <aside
      id="main-sidebar-pane"
      className="panel-card sidebar-pane"
      aria-label={t("sidebar.ariaNav")}
    >
      {menu.popup}
      <div className="sidebar-core-fixed">
        <div className="sidebar-top-row">
          <Tooltip label={t("sidebar.composeNewTip")} shortcut="C">
            <Button
              variant="plain"
              className="compose-cta"
              onClick={() => composeStore.openNewCompose()}
            >
              <Icon name="pen" size={15} />
              <span className="truncate">{t("sidebar.compose")}</span>
            </Button>
          </Tooltip>
        </div>

        <nav className="nav-section" aria-label={t("sidebar.ariaFolders")}>
          {folders.map((item) => {
            const isActive =
              inMail &&
              !isChatMode &&
              !activeLabelId &&
              !mailStore.searchQuery &&
              activeFolder === item.id;
            const count = countForFolder(mails, item.id, folderCounts);
            return (
              <Fragment key={item.id}>
                <Button
                  variant="plain"
                  onContextMenu={(e) => menu.open(e, item.id, item.label)}
                  className={`nav-item ${isActive ? "active" : ""}`}
                  data-nav-current={isActive}
                  aria-current={isActive ? "page" : undefined}
                  onClick={() => openFolder(item.id)}
                >
                  <span className="nav-item-main">
                    <Icon name={item.icon} size={14} />
                    <span className="nav-item-label">{item.label}</span>
                    {item.id === "archive" && <ArchiveUnreadDot />}
                  </span>
                  {count > 0 && <span className="nav-count">{count}</span>}
                </Button>

                {item.id === "inbox" && chatView && (
                  <Button
                    variant="plain"
                    className={`nav-item ${inMail && isChatMode ? "active" : ""}`}
                    data-nav-current={inMail && isChatMode}
                    aria-current={inMail && isChatMode ? "page" : undefined}
                    onClick={chatView.openChatInbox}
                  >
                    <span className="nav-item-main">
                      <Icon name="chatBubble" size={14} />
                      <span className="nav-item-label">
                        {t("chat.navLabel")}
                      </span>
                    </span>
                    {inboxCount > 0 && (
                      <span className="nav-count">{inboxCount}</span>
                    )}
                  </Button>
                )}
              </Fragment>
            );
          })}
          <SpamTrashFolders placement="archive" layout="wide" />
        </nav>
        <CalendarRailEntry layout="wide" />
        <ContactsNavEntry onContactView={onContactView} />
      </div>

      <FadeScroll className="sidebar-scroll" label={t("sidebar.ariaScroll")}>
        <SidebarAccountsAndLabels />
      </FadeScroll>

      <div className="sidebar-footer">
        <SpamTrashFolders placement="bottom" layout="wide" />

        <ProfileSwitcherCard />
      </div>
      {resize && <SidebarResizeHandle {...resize} />}
    </aside>
  );
}
