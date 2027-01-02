import { useId } from "react";
import type { FolderNode } from "../../state/cloudFolders";
import { FolderBranch } from "../folders/FolderBranch";
import { FolderTreeDot } from "../folders/FolderUnreadDot";
import { SidebarAccountActions } from "./SidebarAccountActions";
import { Button } from "../ui/button";
import { useI18n, type TranslationKey } from "../../i18n";
import {
  formatAccountSyncReason,
  isAccountProxyUnreachable,
} from "../../state/accountSyncState";
import { useApp } from "../../state/AppContext";
import { isLocalArchiveAccount, type EmailAccount } from "../../types/account";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { Tooltip } from "../common/Tooltip";

const STATUS_KEYS: Record<EmailAccount["status"], TranslationKey> = {
  connected: "sidebar.statusConnected",
  syncing: "sidebar.statusSyncing",
  "auth-expired": "sidebar.statusAuthExpired",
  error: "sidebar.statusError",
};

export function SidebarAccountRow({
  account: acc,
  displayTitle,
  active,
  isRenaming,
  folders,
  expanded,
  onExpand,
  onCreateFolder,
  onNavigate,
  onOpenRename,
  onOpenContextMenu,
}: {
  account: EmailAccount;
  displayTitle: string;
  active: boolean;
  isRenaming: boolean;
  folders?: FolderNode[];
  expanded: boolean;
  onCreateFolder?: () => void;
  onExpand: (expanded: boolean) => void;
  onNavigate?: () => void;
  onOpenRename: (rect: DOMRect) => void;
  onOpenContextMenu: (x: number, y: number, rowRect: DOMRect) => void;
}) {
  const { workspace, mailStore } = useApp();
  const { lang, t } = useI18n();

  const groupId = useId();
  const hasIssue = acc.status === "error" || acc.status === "auth-expired";
  const proxyBlocked = isAccountProxyUnreachable(acc);
  const isLocalArchive = isLocalArchiveAccount(acc);
  const statusLabel = isLocalArchive
    ? t("mailImport.localArchiveBadge")
    : t(STATUS_KEYS[acc.status] ?? "sidebar.statusError");
  const detail =
    hasIssue && acc.lastError
      ? formatAccountSyncReason(acc, lang)
      : statusLabel;
  const info = [
    acc.email,
    proxyBlocked ? t("networkProxy.accountPaused") : detail,
  ]
    .filter(Boolean)
    .join(" · ");
  const icon = <ProviderIcon provider={acc.provider} size={18} />;
  const toggleLabel = t(
    expanded
      ? "sidebar.collapseAccountFolders"
      : "sidebar.expandAccountFolders",
    { name: displayTitle },
  );
  return (
    <div className="account-branch">
      <div
        className={`account-row ${active ? "active" : ""} ${isRenaming ? "is-renaming" : ""}`}
        data-status={acc.status}
        onContextMenu={(e) => {
          e.preventDefault();
          onOpenContextMenu(
            e.clientX,
            e.clientY,
            e.currentTarget.getBoundingClientRect(),
          );
        }}
      >
        {folders?.length ? (
          <Tooltip label={toggleLabel} placement="right">
            <Button
              variant="plain"
              className="account-expander"
              aria-expanded={expanded}
              aria-controls={groupId}
              aria-label={toggleLabel}
              onClick={() => onExpand(!expanded)}
            >
              {icon}
              {!expanded && <FolderTreeDot nodes={folders} />}
            </Button>
          </Tooltip>
        ) : null}
        <Tooltip
          label={
            displayTitle === acc.email ? info : displayTitle + " · " + info
          }
          delayMs={650}
          badge={acc.unreadCount}
          placement="right"
        >
          <Button
            variant="plain"
            className="account-row-main-btn"
            aria-pressed={active}
            aria-description={
              active ? t("sidebar.clearAccountFilterAria") : undefined
            }
            aria-label={t("sidebar.accountUnreadAria", {
              name: displayTitle,
              status: statusLabel,
              count: acc.unreadCount,
            })}
            onClick={() => {
              if (!active && folders?.length && !expanded) onExpand(true);
              workspace.setScreen("mail");
              mailStore.selectAccount(acc.id);
              onNavigate?.();
            }}
          >
            {!folders?.length && (
              <span className="account-provider">{icon}</span>
            )}
            <span className="account-row-name truncate">{displayTitle}</span>
            {active && (
              <span className="account-selected-dot" aria-hidden="true">
                <Icon name="x" size={12} />
              </span>
            )}
          </Button>
        </Tooltip>
        <SidebarAccountActions
          account={acc}
          displayTitle={displayTitle}
          onCreate={onCreateFolder}
          onRename={onOpenRename}
          onNavigate={onNavigate}
        />
      </div>
      {folders?.length ? (
        <div
          id={groupId}
          role="group"
          aria-label={displayTitle}
          className="account-folders"
          hidden={!expanded}
        >
          {expanded &&
            folders.map((node) => (
              <FolderBranch
                key={node.folder.id}
                node={node}
                depth={0}
                onNavigate={onNavigate}
              />
            ))}
        </div>
      ) : null}
    </div>
  );
}
