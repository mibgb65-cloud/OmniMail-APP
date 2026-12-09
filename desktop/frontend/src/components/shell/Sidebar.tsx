import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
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

interface SidebarProps {
  collapsed?: boolean;
  onToggleCollapse?: () => void;
  resize?: SidebarResizeProps;
  isMac?: boolean;
}

export function Sidebar({
  collapsed = false,
  onToggleCollapse,
  resize,
  isMac = false,
}: SidebarProps = {}) {
  const menu = useFolderReadMenu();
  const { viewport, workspace, mailStore, composeStore } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId } = mailStore;
  const inMail = workspace.screen === "mail";
  const isChatMode = chatView?.viewMode === "chat";

  if (viewport === "compact" || collapsed) {
    return (
      <SidebarIconRail
        onExpand={viewport === "compact" ? undefined : onToggleCollapse}
        isMac={isMac}
      />
    );
  }

  const folders = getMainFolders(t);
  const inboxCount = countForFolder(mails, "inbox", folderCounts);
  const openFolder = (id: typeof activeFolder) => {
    chatView?.setViewMode("list");
    workspace.setScreen("mail");
    mailStore.selectFolder(id);
  };
  const openChatInbox = () => {
    workspace.setScreen("mail");
    if (
      ["drafts", "outbox", "scheduled", "spam", "trash"].includes(activeFolder)
    ) {
      mailStore.selectFolder("inbox");
    }
    chatView?.setViewMode("chat");
  };

  const toggleShortcut = isMac ? "⌘B" : "Ctrl+B";

  return (
    <aside
      id="main-sidebar-pane"
      className="panel-card sidebar-pane"
      aria-label={t("sidebar.ariaNav")}
    >
      {menu.popup}
      <div className="sidebar-core-fixed">
        <div className="sidebar-top-row">
          <button
            type="button"
            className="compose-cta"
            onClick={() => composeStore.openNewCompose()}
          >
            <Icon name="pen" size={15} />
            <span className="truncate">{t("sidebar.compose")}</span>
          </button>
          {onToggleCollapse && (
            <Tooltip
              label={t("sidebar.collapseTip")}
              shortcut={toggleShortcut}
              placement="right"
            >
              <button
                type="button"
                className="icon-btn icon-btn-bordered sidebar-collapse-btn"
                onClick={onToggleCollapse}
                aria-label={t("sidebar.collapseTip")}
              >
                <Icon name="chevronLeft" size={15} />
              </button>
            </Tooltip>
          )}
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
                <button
                  onContextMenu={(e) => menu.open(e, item.id, item.label)}
                  type="button"
                  className={`nav-item ${isActive ? "active" : ""}`}
                  onClick={() => openFolder(item.id)}
                >
                  <span className="nav-item-main">
                    <Icon name={item.icon} size={14} />
                    <span className="nav-item-label">{item.label}</span>
                  </span>
                  {count > 0 && <span className="nav-count">{count}</span>}
                </button>

                {item.id === "inbox" && chatView && (
                  <button
                    type="button"
                    className={`nav-item ${inMail && isChatMode ? "active" : ""}`}
                    onClick={openChatInbox}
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
                  </button>
                )}
              </Fragment>
            );
          })}
        </nav>
        <button
          type="button"
          className={`nav-item ${workspace.screen === "calendar" ? "active" : ""}`}
          onClick={() => workspace.setScreen("calendar")}
        >
          <span className="nav-item-main">
            <Icon name="calendar" size={14} />
            {t("calendar.nav")}
          </span>
        </button>

        <div className="sidebar-divider" />
      </div>

      <FadeScroll className="sidebar-scroll" label={t("sidebar.ariaScroll")}>
        <SidebarAccountsAndLabels />
      </FadeScroll>

      <div className="sidebar-footer">
        <div className="sidebar-footer-pair">
          <button
            type="button"
            className={`sidebar-mini-btn ${inMail && !isChatMode && activeFolder === "spam" && !activeLabelId ? "active" : ""}`}
            onClick={() => openFolder("spam")}
            onContextMenu={(e) => menu.open(e, "spam", t("sidebar.spam"))}
          >
            <Icon name="spam" size={13} />
            <span className="truncate">{t("sidebar.spam")}</span>
          </button>
          <button
            type="button"
            className={`sidebar-mini-btn ${inMail && !isChatMode && activeFolder === "trash" && !activeLabelId ? "active" : ""}`}
            onClick={() => openFolder("trash")}
            onContextMenu={(e) => menu.open(e, "trash", t("sidebar.trash"))}
          >
            <Icon name="trash" size={13} />
            <span className="truncate">{t("sidebar.trash")}</span>
          </button>
        </div>

        <ProfileSwitcherCard />
      </div>
      {resize && <SidebarResizeHandle {...resize} />}
    </aside>
  );
}
