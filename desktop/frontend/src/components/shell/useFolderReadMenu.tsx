import { useEffect, useState, type MouseEvent } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { mailApi } from "../../services/mailApi";
import type { FolderId } from "../../types/mail";
import { canUseFolders } from "../../state/cloudFolders";
import { ActionMenu, type ActionMenuEntry } from "../common/ActionMenu";

export function useFolderReadMenu() {
  const { requestMarkAllRead, triggerSyncAll, mailStore, workspace } = useApp();
  const { t } = useI18n();
  const [menu, setMenu] = useState<{
    profile: string;
    folder: FolderId;
    label: string;
    x: number;
    y: number;
  } | null>(null);
  const [result, setResult] = useState<{ menu: typeof menu; count: number }>();
  const accountsUnread = workspace.accounts.reduce(
    (sum, a) => sum + a.unreadCount,
    0,
  );
  useEffect(() => {
    let active = true;
    if (menu)
      void mailApi
        .countUnreadInScope({ folder: menu.folder }, mailStore.mails)
        .then((count) => {
          if (active) setResult({ menu, count });
        })
        .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [menu, mailStore.mails, mailStore.folderCounts, accountsUnread]);
  const open = (e: MouseEvent, folder: FolderId, label: string) => {
    if (!["inbox", "starred", "archive", "spam", "trash"].includes(folder))
      return;
    e.preventDefault();
    setMenu({
      profile: workspace.activeProfileId,
      x: e.clientX,
      y: e.clientY,
      folder,
      label,
    });
  };
  const count = result?.menu === menu ? result.count : 0;
  const folderActions: ActionMenuEntry[] = [];
  if (menu?.folder === "inbox" && workspace.accounts.some(canUseFolders)) {
    const current = workspace.accounts.find(
      (a) => a.id === mailStore.activeAccountId && canUseFolders(a),
    );
    folderActions.push(
      {
        icon: "folder",
        label: t("folders.new"),
        onSelect: () =>
          workspace.setOverlay({
            type: "create-folder",
            accountId: current?.id,
          }),
      },
      {
        icon: "rule",
        label: t("folders.rules"),
        onSelect: () =>
          workspace.setOverlay({ type: "settings", tab: "rules" }),
      },
      { type: "divider" },
    );
  }
  const popup = menu && menu.profile === workspace.activeProfileId && (
    <ActionMenu
      x={menu.x}
      y={menu.y}
      onClose={() => setMenu(null)}
      items={[
        ...folderActions,
        {
          icon: "checkCheck",
          label: t(
            count
              ? "sidebar.markFolderReadCountMenu"
              : "sidebar.markFolderReadMenu",
            { count },
          ),
          disabled: !count,
          onSelect: () =>
            void requestMarkAllRead({ folder: menu.folder }, count, menu.label),
        },
        {
          icon: "refresh",
          label: t("topbar.syncAllTip"),
          onSelect: triggerSyncAll,
        },
      ]}
    />
  );
  return { open, popup };
}
