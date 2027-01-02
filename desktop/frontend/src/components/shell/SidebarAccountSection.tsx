import { Button } from "../ui/button";
import { useCallback, useId, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitles } from "../../utils/accountDisplay";
import { Icon } from "../common/Icon";
import { canManageFolders, canUseFolders } from "../../state/cloudFolders";
import { FolderLoadStatus } from "../folders/FolderSection";
import { useAccountFolders } from "../folders/useAccountFolders";
import { AccountRenamePopover } from "./AccountRenamePopover";
import { SidebarAccountContextMenu } from "./SidebarAccountContextMenu";
import { SidebarAccountRow } from "./SidebarAccountRow";
import {
  SidebarAccountSectionHeader,
  SidebarAccountSkeleton,
} from "./SidebarAccountSectionHeader";
import { useSidebarAccountsCollapse } from "./useSidebarAccountsCollapse";
import { useAccountFolderExpansion } from "./useAccountFolderExpansion";
import { isWailsDesktop } from "../../state/storageHelpers";

export function SidebarAccountSection({
  onNavigate,
}: {
  onNavigate?: () => void;
}) {
  const { workspace, mailStore } = useApp();
  const { t, lang } = useI18n();
  const accounts = isWailsDesktop()
    ? workspace.accounts
    : workspace.accounts.map((a) => ({
        ...a,
        unreadCount: mailStore.mails.filter(
          (m) => m.accountId === a.id && m.folder === "inbox" && m.unread,
        ).length,
      }));
  const titles = resolveSidebarAccountTitles(accounts, lang);
  const listId = useId();
  const folderGroups = useAccountFolders(workspace.folders);
  const [renaming, setRenaming] = useState<{
    account: EmailAccount;
    rect: DOMRect;
  } | null>(null);
  const [ctxMenu, setCtxMenu] = useState<{
    account: EmailAccount;
    x: number;
    y: number;
    rowRect: DOMRect;
  } | null>(null);

  const handleCollapsedChange = useCallback(
    (collapsed: boolean) => {
      if (collapsed) {
        setCtxMenu(null);
        setRenaming(null);
      }
    },
    [setCtxMenu, setRenaming],
  );
  const { activeAccountId } = mailStore;
  const tree = useAccountFolderExpansion(
    workspace.activeProfileId,
    activeAccountId,
    mailStore.activeFolder,
  );
  const { isCollapsed, toggleCollapsed } = useSidebarAccountsCollapse(
    workspace.activeProfileId,
    handleCollapsedChange,
  );
  const accountsHydrated = workspace.accountsHydrated ?? true;
  const hasAccounts = accounts.length > 0;
  const effectiveCollapsed = hasAccounts && isCollapsed;

  function createFolder(accountId: string) {
    tree.setExpanded(accountId, true);
    onNavigate?.();
    workspace.setOverlay({ type: "create-folder", accountId });
  }

  return (
    <div className="nav-section account-section">
      <SidebarAccountSectionHeader
        listId={listId}
        accountCount={accounts.length}
        accountsHydrated={accountsHydrated}
        collapsed={effectiveCollapsed}
        hasIssueAccount={accounts.some(
          (a) => a.status === "error" || a.status === "auth-expired",
        )}
        showRules={accounts.some(canUseFolders)}
        onClearFilter={
          workspace.screen === "mail" && activeAccountId
            ? () => mailStore.setAccountFilter(null)
            : undefined
        }
        onToggleCollapsed={toggleCollapsed}
        onAddAccount={() => {
          onNavigate?.();
          workspace.setOverlay({ type: "add-account" });
        }}
      />

      {!hasAccounts && !accountsHydrated ? (
        <SidebarAccountSkeleton />
      ) : !hasAccounts ? (
        <Button
          variant="plain"
          className="account-empty-card"
          aria-label={t("sidebar.addFirstAccount")}
          onClick={() => {
            onNavigate?.();
            workspace.setOverlay({ type: "add-account" });
          }}
        >
          <div className="account-empty-head">
            <span className="account-empty-plus" aria-hidden="true">
              <Icon name="plus" size={16} />
            </span>
            <div className="account-empty-meta">
              <span className="account-empty-title truncate">
                {t("sidebar.noAccountsTitle")}
              </span>
              <span className="account-empty-sub truncate">
                {t("sidebar.noAccountsSub")}
              </span>
            </div>
          </div>
        </Button>
      ) : !effectiveCollapsed ? (
        <div id={listId} className="nav-section-list">
          <FolderLoadStatus />
          {accounts.map((acc, index) => (
            <SidebarAccountRow
              key={JSON.stringify([workspace.activeProfileId, acc.id])}
              account={acc}
              displayTitle={titles[index]}
              folders={folderGroups.get(acc.id)}
              expanded={!tree.collapsed.has(acc.id)}
              onCreateFolder={
                canManageFolders(acc, workspace.folders)
                  ? () => createFolder(acc.id)
                  : undefined
              }
              onExpand={(expanded) => tree.setExpanded(acc.id, expanded)}
              active={workspace.screen === "mail" && activeAccountId === acc.id}
              isRenaming={renaming?.account.id === acc.id}
              onNavigate={onNavigate}
              onOpenRename={(rect) => setRenaming({ account: acc, rect })}
              onOpenContextMenu={(x, y, rowRect) =>
                setCtxMenu({ account: acc, x, y, rowRect })
              }
            />
          ))}
        </div>
      ) : null}

      {!effectiveCollapsed && ctxMenu && (
        <SidebarAccountContextMenu
          account={ctxMenu.account}
          x={ctxMenu.x}
          y={ctxMenu.y}
          onClose={() => setCtxMenu(null)}
          onCreateFolder={() => createFolder(ctxMenu.account.id)}
          onRename={() =>
            setRenaming({
              account: ctxMenu.account,
              rect: ctxMenu.rowRect,
            })
          }
        />
      )}

      {!effectiveCollapsed && renaming && (
        <AccountRenamePopover
          account={renaming.account}
          anchorRect={renaming.rect}
          onClose={() => setRenaming(null)}
        />
      )}
    </div>
  );
}
