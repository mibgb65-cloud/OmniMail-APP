import { Fragment } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { CalendarRailEntry } from "./CalendarRailEntry";
import { Tooltip } from "../common/Tooltip";
import {
  MAIN_FOLDERS,
  countForFolder,
  getMainFolders,
  mainFolders,
  type MainFolderItem,
} from "./sidebarFolders";

export {
  MAIN_FOLDERS,
  countForFolder,
  getMainFolders,
  mainFolders,
  type MainFolderItem,
};

const NON_CHAT_FOLDERS = ["drafts", "outbox", "scheduled", "spam", "trash"];

export function SidebarIconRail({
  onExpand,
  isMac = false,
}: { onExpand?: () => void; isMac?: boolean } = {}) {
  const { workspace, mailStore, composeStore, aiStore } = useApp();
  const chatView = useOptionalChatView();
  const { t, localizeText } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId, searchQuery } =
    mailStore;
  const folders = getMainFolders(t);
  const inMail = workspace.screen === "mail";
  const isChatMode = chatView?.viewMode === "chat";
  const inboxCount = countForFolder(mails, "inbox", folderCounts);

  const openSidebarOrDrawer = () => {
    if (onExpand) {
      onExpand();
      return;
    }
    aiStore.setAiOpen(false);
    workspace.setLeftNavOpen(true);
  };
  const toggleTip = onExpand
    ? t("sidebar.expandTip")
    : t("sidebar.openDrawerTip");
  const toggleShortcut = onExpand ? (isMac ? "⌘B" : "Ctrl+B") : undefined;

  return (
    <aside
      className="panel-card icon-rail-pane"
      aria-label={t("sidebar.iconRailAria")}
    >
      <div className="icon-rail-stack">
        <Tooltip label={toggleTip} shortcut={toggleShortcut} placement="right">
          <button
            type="button"
            className="icon-rail-btn icon-rail-trigger"
            onClick={openSidebarOrDrawer}
            aria-label={toggleTip}
          >
            <Icon name={onExpand ? "chevronRight" : "menu"} size={15} />
          </button>
        </Tooltip>

        <Tooltip
          label={t("sidebar.composeNewTip")}
          shortcut="C"
          placement="right"
        >
          <button
            type="button"
            className="icon-rail-compose"
            onClick={() => composeStore.openNewCompose()}
            aria-label={t("sidebar.compose")}
          >
            <Icon name="pen" size={15} />
          </button>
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
                <button
                  type="button"
                  className={`icon-rail-btn ${isActive ? "active" : ""}`}
                  onClick={() => {
                    chatView?.setViewMode("list");
                    workspace.setScreen("mail");
                    mailStore.selectFolder(item.id);
                  }}
                  aria-label={item.label}
                >
                  <Icon name={item.icon} size={15} />
                </button>
              </Tooltip>

              {item.id === "inbox" && chatView && (
                <Tooltip
                  label={t("chat.navLabel")}
                  badge={inboxCount}
                  shortcut="Alt+V"
                  placement="right"
                >
                  <button
                    type="button"
                    className={`icon-rail-btn ${inMail && isChatMode ? "active" : ""}`}
                    onClick={() => {
                      workspace.setScreen("mail");
                      if (NON_CHAT_FOLDERS.includes(activeFolder)) {
                        mailStore.selectFolder("inbox");
                      }
                      chatView.setViewMode("chat");
                    }}
                    aria-label={t("chat.navLabel")}
                  >
                    <Icon name="chatBubble" size={15} />
                  </button>
                </Tooltip>
              )}
            </Fragment>
          );
        })}
      </div>

      <div className="icon-rail-stack">
        <CalendarRailEntry />
        {workspace.accounts.length === 0 ? (
          <Tooltip label={t("topbar.addFirstAccountTip")} placement="right">
            <button
              type="button"
              className="icon-rail-accounts-badge is-empty"
              onClick={() => workspace.setOverlay({ type: "add-account" })}
              aria-label={t("topbar.addFirstAccountTip")}
            >
              <Icon name="plus" size={10} /> {t("sidebar.railAddAccount")}
            </button>
          </Tooltip>
        ) : (
          <Tooltip
            label={t("sidebar.railSwitchAccountsTip")}
            badge={workspace.accounts.length}
            placement="right"
          >
            <button
              type="button"
              className="icon-rail-accounts-badge"
              onClick={openSidebarOrDrawer}
              aria-label={t("sidebar.railSwitchAccountsTip")}
            >
              {t("sidebar.railAccountsCount", {
                count: workspace.accounts.length,
              })}
            </button>
          </Tooltip>
        )}
        <Tooltip
          label={t("sidebar.railSwitchProfileTip", {
            name: localizeText(
              workspace.activeProfile?.name || t("common.personalWorkspace"),
            ),
          })}
          placement="right"
        >
          <button
            type="button"
            className="profile-avatar icon-rail-avatar"
            onClick={() =>
              workspace.setOverlay({ type: "profile-manage", mode: "switch" })
            }
            aria-label={t("sidebar.switchProfileAria")}
          >
            {localizeText(
              workspace.activeProfile?.badge || t("common.personalBadge"),
            )}
          </button>
        </Tooltip>
      </div>
    </aside>
  );
}
