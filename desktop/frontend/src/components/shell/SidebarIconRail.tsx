import { ContactsNavEntry, type ContactsEntryProps } from "./ContactsNavEntry";
import { ProfileSwitcherCard } from "./ProfileSwitcherCard";
import { SpamTrashFolders } from "./SpamTrashFolders";
import { Button } from "../ui/button";
import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { CalendarRailEntry } from "./CalendarRailEntry";
import { Tooltip } from "../common/Tooltip";
import { countForFolder, getMainFolders } from "./sidebarFolders";
import { ArchiveUnreadDot, FolderListDot } from "../folders/FolderUnreadDot";
export * from "./sidebarFolders";

export function SidebarIconRail({ onContactView }: ContactsEntryProps) {
  const { workspace, mailStore, composeStore } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId, searchQuery } =
    mailStore;
  const folders = getMainFolders(t);
  const inMail = workspace.screen === "mail" && !workspace.leftNavOpen;
  const isChatMode = chatView?.viewMode === "chat";
  const cloudCurrent =
    inMail &&
    !isChatMode &&
    !activeLabelId &&
    !searchQuery &&
    activeFolder.startsWith("imap:");
  const inboxCount = countForFolder(mails, "inbox", folderCounts);

  return (
    <aside
      className="panel-card icon-rail-pane"
      aria-label={t("sidebar.iconRailAria")}
    >
      <div className="icon-rail-stack">
        <Tooltip
          label={t("sidebar.composeNewTip")}
          shortcut="C"
          placement="right"
        >
          <Button
            variant="plain"
            className="icon-rail-compose"
            onClick={() => composeStore.openNewCompose()}
            aria-label={t("sidebar.compose")}
          >
            <Icon name="pen" size={15} />
          </Button>
        </Tooltip>

        <div className="icon-rail-divider" />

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
              <Tooltip
                label={item.label}
                badge={count}
                shortcut={item.shortcut}
                placement="right"
              >
                <Button
                  variant="plain"
                  className={`icon-rail-btn ${isActive ? "active" : ""}`}
                  data-nav-current={isActive}
                  aria-current={isActive ? "page" : undefined}
                  onClick={() => {
                    chatView?.setViewMode("list");
                    workspace.setScreen("mail");
                    mailStore.selectFolder(item.id);
                  }}
                  aria-label={item.label}
                >
                  <Icon name={item.icon} size={15} />
                  {item.id === "archive" && <ArchiveUnreadDot />}
                </Button>
              </Tooltip>

              {item.id === "inbox" && chatView && (
                <Tooltip
                  label={t("chat.navLabel")}
                  badge={inboxCount}
                  shortcut="Alt+V"
                  placement="right"
                >
                  <Button
                    variant="plain"
                    className={`icon-rail-btn ${inMail && isChatMode ? "active" : ""}`}
                    data-nav-current={inMail && isChatMode}
                    aria-current={inMail && isChatMode ? "page" : undefined}
                    onClick={chatView.openChatInbox}
                    aria-label={t("chat.navLabel")}
                  >
                    <Icon name="chatBubble" size={15} />
                  </Button>
                </Tooltip>
              )}
            </Fragment>
          );
        })}
        <Tooltip placement="right" label={t("folders.title")}>
          <Button
            variant="plain"
            aria-label={t("folders.title")}
            className={`icon-rail-btn ${cloudCurrent ? "active" : ""}`}
            data-nav-current={cloudCurrent}
            aria-current={cloudCurrent ? "page" : undefined}
            onClick={() => workspace.setOverlay({ type: "folders" })}
          >
            <Icon name="folder" size={15} />
            <FolderListDot />
          </Button>
        </Tooltip>
        <SpamTrashFolders placement="archive" layout="rail" />
        <CalendarRailEntry />
        <ContactsNavEntry layout="rail" onContactView={onContactView} />
      </div>

      <div className="icon-rail-stack">
        <SpamTrashFolders placement="bottom" layout="rail" />
        {workspace.accounts.length === 0 && (
          <Tooltip label={t("topbar.addFirstAccountTip")} placement="right">
            <Button
              variant="plain"
              className="icon-rail-accounts-badge is-empty"
              onClick={() => workspace.setOverlay({ type: "add-account" })}
              aria-label={t("topbar.addFirstAccountTip")}
            >
              <Icon name="plus" size={10} /> {t("sidebar.railAddAccount")}
            </Button>
          </Tooltip>
        )}
        <ProfileSwitcherCard rail />
      </div>
    </aside>
  );
}
