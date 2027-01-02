import { ContactsNavEntry, type ContactsEntryProps } from "./ContactsNavEntry";
import { CalendarRailEntry } from "./CalendarRailEntry";
import { SpamTrashFolders } from "./SpamTrashFolders";
import { Button } from "../ui/button";
import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { ArchiveUnreadDot } from "../folders/FolderUnreadDot";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ProfileSwitcherCard } from "./ProfileSwitcherCard";
import { SidebarAccountsAndLabels } from "./SidebarAccountsAndLabels";
import { countForFolder, getMainFolders } from "./SidebarIconRail";
import { useFolderReadMenu } from "./useFolderReadMenu";

export function LeftNavDrawer({
  closing = false,
  onContactView,
}: ContactsEntryProps & { closing?: boolean }) {
  const menu = useFolderReadMenu();
  const { workspace, mailStore, composeStore } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId, searchQuery } =
    mailStore;
  const folders = getMainFolders(t);
  const inMail = workspace.screen === "mail";
  const isChatMode = chatView?.viewMode === "chat";
  const inboxCount = countForFolder(mails, "inbox", folderCounts);

  const close = () => workspace.setLeftNavOpen(false);
  const openDrawerFolder = (folderId: typeof activeFolder) => {
    chatView?.setViewMode("list");
    workspace.setScreen("mail");
    mailStore.selectFolder(folderId);
    close();
  };

  return (
    <div
      className="workspace-drawer-layer"
      data-closing={closing ? "true" : "false"}
      role="dialog"
      inert={closing}
      aria-label={t("sidebar.drawerAria")}
    >
      <div
        className="drawer-scrim"
        onClick={close}
        aria-label={t("sidebar.drawerScrimAria")}
      />
      <aside className="panel-card left-nav-drawer">
        {menu.popup}
        <div className="sidebar-core-fixed">
          <div className="drawer-head-row">
            <div className="row" style={{ gap: 6, minWidth: 0 }}>
              <strong className="drawer-head-title truncate">
                {t("sidebar.drawerTitle")}
              </strong>
            </div>
            <Tooltip label={t("sidebar.closeDrawerTip")} shortcut="Esc">
              <Button
                variant="icon"
                className="drawer-close-btn"
                onClick={close}
                aria-label={t("sidebar.closeDrawerTip")}
              >
                <Icon name="x" size={13} />
              </Button>
            </Tooltip>
          </div>

          <Button
            variant="plain"
            className="compose-cta compose-cta-drawer"
            onClick={() => {
              close();
              composeStore.openNewCompose();
            }}
          >
            <Icon name="pen" size={15} />
            <span>{t("sidebar.compose")}</span>
          </Button>

          <nav
            className="nav-section"
            aria-label={t("sidebar.ariaCoreFolders")}
          >
            {folders.map((item) => {
              const isActive =
                inMail &&
                !isChatMode &&
                !activeLabelId &&
                !searchQuery &&
                activeFolder === item.id;
              const count = countForFolder(mails, item.id, folderCounts);
              return (
                <Fragment key={item.id}>
                  <Button
                    variant="plain"
                    onContextMenu={(e) => menu.open(e, item.id, item.label)}
                    className={`nav-item nav-item-drawer ${isActive ? "active" : ""}`}
                    data-nav-current={isActive}
                    aria-current={isActive ? "page" : undefined}
                    onClick={() => openDrawerFolder(item.id)}
                  >
                    <span className="nav-item-main">
                      <Icon name={item.icon} size={13} />
                      <span className="nav-item-label">{item.label}</span>
                      {item.id === "archive" && <ArchiveUnreadDot />}
                    </span>
                    {count > 0 && <span className="nav-count">{count}</span>}
                  </Button>

                  {item.id === "inbox" && chatView && (
                    <Button
                      variant="plain"
                      className={`nav-item nav-item-drawer ${inMail && isChatMode ? "active" : ""}`}
                      data-nav-current={inMail && isChatMode}
                      aria-current={inMail && isChatMode ? "page" : undefined}
                      onClick={() => {
                        chatView.openChatInbox();
                        close();
                      }}
                    >
                      <span className="nav-item-main">
                        <Icon name="chatBubble" size={13} />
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
            <SpamTrashFolders placement="archive" layout="drawer" />
          </nav>
          <CalendarRailEntry layout="drawer" />
          <ContactsNavEntry layout="drawer" onContactView={onContactView} />
        </div>

        <FadeScroll className="sidebar-scroll" label={t("sidebar.ariaScroll")}>
          <SidebarAccountsAndLabels onNavigate={close} />
        </FadeScroll>

        <div className="sidebar-footer">
          <SpamTrashFolders placement="bottom" layout="drawer" />

          <ProfileSwitcherCard compact />
        </div>
      </aside>
    </div>
  );
}
