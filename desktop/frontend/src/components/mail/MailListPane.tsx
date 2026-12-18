import { findFolder, folderPath } from "../../state/cloudFolders";
import { Button } from "../ui/button";
import { useState, type CSSProperties, type MouseEvent } from "react";
import { isSyncLabelActive, useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isFolderHistorySyncRunning } from "../../state/historyMailDelta";
import { hasActiveSearchCriteria } from "../../state/mailListBackfillPolicy";
import type { MailFilterTab, MailItem } from "../../types/mail";
import { AgentInboxFocusBanner } from "./AgentInboxFocusBanner";
import { MailContextMenu } from "./MailContextMenu";
import { MailListBatchBar } from "./MailListExtras";
import { MailListBody } from "./MailListBody";
import { MailListHeaderActions } from "./MailListHeaderActions";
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
  const displayTotal = mailStore.totalCount || filteredMails.length;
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
  const subtitle =
    mailStore.isInitialLoading || workspace.accountsHydrated === false
      ? t("mailList.loadingEmailsSubtitle")
      : activeAccount || !showCount
        ? t("mailList.accountSubtitle", {
            tag:
              activeAccount?.shortTag ??
              t("sidebar.workspaceAccounts", { count: accounts }),
            total: displayTotal,
          })
        : t("mailList.unifiedSubtitle", { accounts, unread: badgeCount });
  const tabs: Array<{ id: MailFilterTab; label: string }> = [
    { id: "all", label: t("mailList.tabAll") },
  ];
  if (showUnread)
    tabs.push({
      id: "unread",
      label:
        isCompact || badgeCount <= 0
          ? t("mailList.tabUnread")
          : t("mailList.tabUnreadCount", { count: badgeCount }),
    });
  tabs.push(
    { id: "starred", label: t("mailList.tabStarred") },
    { id: "attachments", label: t("mailList.tabFiles") },
  );
  const activeTabIdx = Math.max(
    0,
    tabs.findIndex((item) => item.id === filterTab),
  );
  const handleContext = (mail: MailItem, e: MouseEvent<HTMLElement>) => {
    e.preventDefault();
    e.stopPropagation();
    if (e.type === "click") {
      const anchor = e.currentTarget.getBoundingClientRect();
      setMenuState({ mail, x: anchor.right, y: anchor.bottom });
    } else {
      setMenuState({ mail, x: e.clientX, y: e.clientY });
    }
  };

  return (
    <section
      className="panel-card mail-list-pane"
      aria-label={t("mailList.ariaPane")}
    >
      <div className="list-header" data-scrolled={listScroll.scrolled}>
        <div className="list-title-row">
          <div style={{ minWidth: 0, flex: 1 }}>
            <div className="row" style={{ gap: 6, minWidth: 0 }}>
              <h1 className="list-title truncate" title={title}>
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
          </div>

          <MailListHeaderActions
            isBusy={isBusy}
            isCompact={isCompact}
            readOnlyExit={readOnlyExit}
            trashCount={filteredMails.length}
          />
        </div>

        <div
          className="filter-tabs"
          role="tablist"
          style={
            {
              "--active-tab-idx": activeTabIdx,
              "--tab-count": tabs.length,
            } as CSSProperties
          }
        >
          <span className="filter-tabs-indicator" aria-hidden="true" />
          {tabs.map((tab) => (
            <Button
              variant="plain"
              key={tab.id}
              role="tab"
              aria-selected={filterTab === tab.id}
              className={`filter-tab ${filterTab === tab.id ? "active" : ""}`}
              onClick={() => mailStore.setFilterTab(tab.id)}
            >
              {tab.label}
            </Button>
          ))}
        </div>
        <div
          className="list-refresh-bar"
          data-active={isBusy}
          aria-hidden="true"
        >
          <span className="list-refresh-bar-fill" />
        </div>
      </div>

      <MailListBatchBar />
      <AgentInboxFocusBanner />

      <MailListBody
        compact={isCompact}
        displayTotal={displayTotal}
        backgroundHistorySyncing={backgroundHistorySyncing}
        onContextMenu={handleContext}
        readOnlyExit={readOnlyExit}
      />
      <MailContextMenu state={menuState} onClose={() => setMenuState(null)} />
    </section>
  );
}
