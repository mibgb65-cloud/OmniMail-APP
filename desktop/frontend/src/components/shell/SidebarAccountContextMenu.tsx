import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { canManageFolders } from "../../state/cloudFolders";
import { isLocalArchiveAccount, type EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { ActionMenu } from "../common/ActionMenu";

export function SidebarAccountContextMenu({
  account,
  x,
  y,
  onClose,
  onRename,
  onCreateFolder,
}: {
  account: EmailAccount;
  x: number;
  y: number;
  onClose: () => void;
  onRename: () => void;
  onCreateFolder: () => void;
}) {
  const { workspace, triggerSyncAccount, requestMarkAllRead } = useApp();
  const { t, lang } = useI18n();

  return (
    <ActionMenu
      x={x}
      y={y}
      minWidth={196}
      onClose={onClose}
      items={[
        {
          icon: "checkCheck",
          label: t(
            account.unreadCount
              ? "sidebar.markAccountReadCountMenu"
              : "sidebar.markAccountReadMenu",
            { count: account.unreadCount },
          ),
          disabled: !account.unreadCount,
          onSelect: () =>
            void requestMarkAllRead(
              { accountId: account.id, folder: "inbox" },
              account.unreadCount,
              resolveSidebarAccountTitle(account, lang),
            ),
        },
        ...(canManageFolders(account, workspace.folders)
          ? [
              {
                icon: "folder" as const,
                label: t("folders.new"),
                onSelect: onCreateFolder,
              },
            ]
          : []),
        {
          label: t("sidebar.renameAccountBtn"),
          icon: "pencil",
          onSelect: onRename,
        },
        ...(isLocalArchiveAccount(account)
          ? []
          : [
              {
                label: t("sidebar.syncAccountNowMenu"),
                icon: "refresh" as const,
                onSelect: () => triggerSyncAccount(account.id),
              },
            ]),
        {
          label: t("mailImport.sidebarMenuImport"),
          icon: "upload",
          onSelect: () =>
            workspace.setOverlay({
              type: "mail-import",
              accountId: account.id,
            }),
        },
        { type: "divider" },
        {
          label: t("sidebar.accountSettingsMenu"),
          icon: "settings",
          onSelect: () =>
            workspace.setOverlay({
              type: "settings",
              tab: "accounts",
              accountId: account.id,
            }),
        },
      ]}
    />
  );
}
