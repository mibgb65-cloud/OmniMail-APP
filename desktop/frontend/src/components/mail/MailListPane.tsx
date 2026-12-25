import { findFolder, folderPath } from "../../state/cloudFolders";
import { MailListFilters } from "./MailListFilters";
import { useState, type MouseEvent } from "react";
import { isSyncLabelActive, useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { messageCount } from "../../state/senderGroups";
import { isFolderHistorySyncRunning } from "../../state/historyMailDelta";
import { hasActiveSearchCriteria } from "../../state/mailListBackfillPolicy";
import type { MailItem } from "../../types/mail";
import { AgentInboxFocusBanner } from "./AgentInboxFocusBanner";
import { MailContextMenu } from "./MailContextMenu";
import { SenderGroupBack } from "./sender-groups/SenderGroupBack";
import { MailListBatchBar } from "./MailListExtras";
import { MailListBody } from "./MailListBody";
import { MailListHeaderActions } from "./MailListHeaderActions";
import { MailListResizeHandle } from "./MailListResizeHandle";
import { folderTitleKey, supportsUnreadTab } from "../../state/unreadScope";

export function MailListPane({
  readOnlyExit = false,
}: {
  readOnlyExit?: boolean;
}) {
  const { t } = useI18n();
  const { viewport, workspace, mailStore, fullSyncStore, scopeUnreadCount } =
    useApp();
  const [menuState, setMenuState] = useState<{
    scope: string;
    mail: MailItem;
    x: number;
    y: number;
  } | null>(null);
  const {
    filteredMails,
    activeFolder,
    activeAccountId,
    activeLabelId,
    labels,
    filterTab,
    searchQuery,
    listScroll,
  } = mailStore;
  const isCompact = viewport === "compact";
  const activeAccount = workspace.accounts.find(
    (a) => a.id === activeAccountId,
  );
  const activeLabel = labels.find((l) => l.id === activeLabelId);
  const cloud = findFolder(workspace.folders, activeFolder);
  const title = searchQuery.trim()
    ? t("mailList.searchTitle", { query: searchQuery.trim() })
    : activeLabel
      ? t("mailList.labelTitle", { name: activeLabel.name })
      : cloud
        ? folderPath(cloud)
        : t(folderTitleKey(activeFolder));
  const syncing =
    isSyncLabelActive(workspace.syncLabel) ||
    workspace.accounts.some((a) => a.status === "syncing");
  const isBusy =
    mailStore.isInitialLoading || mailStore.isRefreshing || syncing;
  const showUnread = supportsUnreadTab(activeFolder, activeLabelId);
  const showCount =
    showUnread && (filterTab === "all" || filterTab === "unread");
  const badgeCount = showCount ? scopeUnreadCount : 0;
  const displayTotal = mailStore.totalCount || messageCount(filteredMails);
  const backgroundHistorySyncing = isFolderHistorySyncRunning(
    fullSyncStore?.byAccount,
    {
      activeAccountId,
      activeFolder,
      activeLabelId,
      hasSearchCriteria: hasActiveSearchCriteria(
        searchQuery,
        mailStore.advSearch,
      ),
    },
  );
  const accounts = workspace.accounts.length;
  const loading =
    mailStore.isInitialLoading || workspace.accountsHydrated === false;
  const subtitle = loading
    ? t("mailList.loadingEmailsSubtitle")
    : activeAccount || !showCount
      ? t("mailList.accountSubtitle", {
          tag:
            activeAccount?.shortTag ??
            t("sidebar.workspaceAccounts", { count: accounts }),
          total: displayTotal,
        })
      : t("mailList.unifiedSubtitle", { accounts, unread: badgeCount });
  const scope = JSON.stringify([
    workspace.activeProfileId,
    mailStore.listScopeKey,
  ]);
  const handleContext = (mail: MailItem, e: MouseEvent<HTMLElement>) => {
    e.preventDefault();
    e.stopPropagation();
    if (e.type === "click") {
      const anchor = e.currentTarget.getBoundingClientRect();
      setMenuState({ scope, mail, x: anchor.right, y: anchor.bottom });
    } else {
      setMenuState({ scope, mail, x: e.clientX, y: e.clientY });
    }
  };

  return (
    <section
      className="panel-card mail-list-pane sheet-pane sheet-divider-end mail-inbox-list"
      aria-label={t("mailList.ariaPane")}
    >
      <div className="list-header" data-scrolled={listScroll.scrolled}>
        <div className="list-title-row">
          <div style={{ minWidth: 0, flex: 1 }}>
            <div className="row" style={{ gap: 6, minWidth: 0 }}>
              <h1
                className="list-title truncate"
                title={[title, activeAccount?.email, subtitle]
                  .filter(Boolean)
                  .join(" · ")}
              >
                {title}
              </h1>
              {isCompact && badgeCount > 0 && (
                <span className="list-unread-badge">{badgeCount}</span>
              )}
            </div>
            {(!isCompact || activeAccount) && (
              <p
                className="list-subtitle truncate"
                title={activeAccount?.email}
              >
                {subtitle}
              </p>
            )}
            {!loading && badgeCount > 0 && (
              <span className="list-narrow-count truncate">
                {t("mailList.tabUnreadCount", { count: badgeCount })}
              </span>
            )}
          </div>

          <MailListHeaderActions
            isBusy={isBusy}
            readOnlyExit={readOnlyExit}
            trashCount={
              mailStore.senderGroups?.focus ? 0 : messageCount(filteredMails)
            }
          />
        </div>

        <MailListFilters
          showUnread={showUnread}
          badgeCount={isCompact ? 0 : badgeCount}
        />
        <div
          className="list-refresh-bar"
          data-active={isBusy}
          aria-hidden="true"
        >
          <span className="list-refresh-bar-fill" />
        </div>
      </div>

      {mailStore.checkedIds.length > 0 && <MailListBatchBar />}
      <SenderGroupBack />
      <AgentInboxFocusBanner />

      <MailListBody
        compact={isCompact}
        displayTotal={displayTotal}
        backgroundHistorySyncing={backgroundHistorySyncing}
        onContextMenu={handleContext}
        readOnlyExit={readOnlyExit}
      />
      <MailContextMenu
        key={scope}
        state={menuState?.scope === scope ? menuState : null}
        onClose={() => setMenuState(null)}
      />
      {!readOnlyExit && <MailListResizeHandle />}
    </section>
  );
}
