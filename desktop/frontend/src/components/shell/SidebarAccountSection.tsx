import { useCallback, useId, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import { Icon } from "../common/Icon";
import { AccountRenamePopover } from "./AccountRenamePopover";
import { SidebarAccountContextMenu } from "./SidebarAccountContextMenu";
import { SidebarAccountRow } from "./SidebarAccountRow";
import {
  SidebarAccountSectionHeader,
  SidebarAccountSkeleton,
} from "./SidebarAccountSectionHeader";
import { useSidebarAccountsCollapse } from "./useSidebarAccountsCollapse";
import { isWailsDesktop } from "../../state/storageHelpers";

export function SidebarAccountSection({
  onNavigate,
}: {
  onNavigate?: () => void;
}) {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  const accounts = isWailsDesktop()
    ? workspace.accounts
    : workspace.accounts.map((a) => ({
        ...a,
        unreadCount: mailStore.mails.filter(
          (m) => m.accountId === a.id && m.folder === "inbox" && m.unread,
        ).length,
      }));
  const listId = useId();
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

  const handleCollapsedChange = useCallback((collapsed: boolean) => {
    if (collapsed) {
      setCtxMenu(null);
      setRenaming(null);
    }
  }, []);
  const { activeAccountId } = mailStore;
  const { isCollapsed, toggleCollapsed } = useSidebarAccountsCollapse(
    workspace.activeProfileId,
    handleCollapsedChange,
  );
  const accountsHydrated = workspace.accountsHydrated ?? true;
  const hasAccounts = accounts.length > 0;
  const effectiveCollapsed = hasAccounts && isCollapsed;
  const hasIssueAccount = accounts.some(
    (a) => a.status === "error" || a.status === "auth-expired",
  );
  const activeAccount =
    workspace.screen === "mail" && activeAccountId !== null
      ? (accounts.find((a) => a.id === activeAccountId) ?? null)
      : null;

  return (
    <div className="nav-section">
      <SidebarAccountSectionHeader
        listId={listId}
        accountCount={accounts.length}
        accountsHydrated={accountsHydrated}
        collapsed={effectiveCollapsed}
        hasIssueAccount={hasIssueAccount}
        activeAccount={activeAccount}
        onToggleCollapsed={toggleCollapsed}
        onAddAccount={() => {
          onNavigate?.();
          workspace.setOverlay({ type: "add-account" });
        }}
        onClearAccountFilter={() => {
          mailStore.selectAccount(null);
          onNavigate?.();
        }}
      />

      {!hasAccounts && !accountsHydrated ? (
        <SidebarAccountSkeleton />
      ) : !hasAccounts ? (
        <button
          type="button"
          className="account-empty-card"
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
          <span className="account-empty-cta">
            <Icon name="plus" size={12} /> {t("sidebar.addFirstAccount")}
          </span>
        </button>
      ) : !effectiveCollapsed ? (
        <div id={listId} className="nav-section-list">
          {accounts.map((acc) => (
            <SidebarAccountRow
              key={acc.id}
              account={acc}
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
