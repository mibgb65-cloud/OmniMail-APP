import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ProfileSwitcherCard } from "./ProfileSwitcherCard";
import { SidebarAccountsAndLabels } from "./SidebarAccountsAndLabels";
import { countForFolder, getMainFolders } from "./SidebarIconRail";
import { useFolderReadMenu } from "./useFolderReadMenu";

export function LeftNavDrawer({ closing = false }: { closing?: boolean }) {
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
              <span className="drawer-mode-chip">
                {t("sidebar.drawerModeChip")}
              </span>
            </div>
            <Tooltip label={t("sidebar.closeDrawerTip")} shortcut="Esc">
              <button
                type="button"
                className="icon-btn icon-btn-bordered drawer-close-btn"
                onClick={close}
                aria-label={t("sidebar.closeDrawerTip")}
              >
                <Icon name="x" size={13} />
              </button>
            </Tooltip>
          </div>

          <button
            type="button"
            className="compose-cta compose-cta-drawer"
            onClick={() => {
              close();
              composeStore.openNewCompose();
            }}
          >
            <Icon name="pen" size={14} />
            <span>{t("sidebar.compose")}</span>
          </button>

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
                  <button
                    onContextMenu={(e) => menu.open(e, item.id, item.label)}
                    type="button"
                    className={`nav-item nav-item-drawer ${isActive ? "active" : ""}`}
                    onClick={() => openDrawerFolder(item.id)}
                  >
                    <span className="nav-item-main">
                      <Icon name={item.icon} size={13} />
                      <span className="nav-item-label">{item.label}</span>
                    </span>
                    {count > 0 && <span className="nav-count">{count}</span>}
                  </button>

                  {item.id === "inbox" && chatView && (
                    <button
                      type="button"
                      className={`nav-item nav-item-drawer ${inMail && isChatMode ? "active" : ""}`}
                      onClick={() => {
                        workspace.setScreen("mail");
                        if (
                          [
                            "drafts",
                            "outbox",
                            "scheduled",
                            "spam",
                            "trash",
                          ].includes(activeFolder)
                        ) {
                          mailStore.selectFolder("inbox");
                        }
                        chatView.setViewMode("chat");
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
                    </button>
                  )}
                </Fragment>
              );
            })}
          </nav>
          <button
            type="button"
            className={`nav-item nav-item-drawer ${workspace.screen === "calendar" ? "active" : ""}`}
            onClick={() => {
              close();
              workspace.setScreen("calendar");
            }}
          >
            <span className="nav-item-main">
              <Icon name="calendar" size={13} />
              {t("calendar.nav")}
            </span>
          </button>

          <div className="sidebar-divider" />
        </div>

        <FadeScroll className="sidebar-scroll" label={t("sidebar.ariaScroll")}>
          <SidebarAccountsAndLabels onNavigate={close} />
        </FadeScroll>

        <div className="sidebar-footer">
          <div className="sidebar-footer-pair">
            <button
              type="button"
              className={`sidebar-mini-btn ${inMail && !isChatMode && activeFolder === "spam" && !activeLabelId ? "active" : ""}`}
              onContextMenu={(e) => menu.open(e, "spam", t("sidebar.spam"))}
              onClick={() => openDrawerFolder("spam")}
            >
              <Icon name="spam" size={13} />
              <span>{t("sidebar.spam")}</span>
            </button>
            <button
              type="button"
              className={`sidebar-mini-btn ${inMail && !isChatMode && activeFolder === "trash" && !activeLabelId ? "active" : ""}`}
              onContextMenu={(e) => menu.open(e, "trash", t("sidebar.trash"))}
              onClick={() => openDrawerFolder("trash")}
            >
              <Icon name="trash" size={13} />
              <span>{t("sidebar.trash")}</span>
            </button>
          </div>

          <ProfileSwitcherCard compact />
        </div>
      </aside>
    </div>
  );
}
