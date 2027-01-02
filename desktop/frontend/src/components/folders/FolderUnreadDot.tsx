import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { FolderNode } from "../../state/cloudFolders";
import { isWailsDesktop } from "../../state/storageHelpers";
import { countForFolder } from "../shell/sidebarFolders";

function FolderUnreadDot() {
  const { t } = useI18n();
  return (
    <span
      className="folder-unread-dot"
      role="img"
      aria-label={t("mailList.unreadDotAria")}
    />
  );
}

export function FolderTreeDot({
  nodes,
  unread = 0,
}: {
  nodes: FolderNode[];
  unread?: number;
}) {
  const { mailStore } = useApp();
  const { mails, folderCounts } = mailStore;
  function hasUnread(node: FolderNode): boolean {
    return (
      countForFolder(mails, node.folder.id, folderCounts) > 0 ||
      node.children.some(hasUnread)
    );
  }
  return unread > 0 || nodes.some(hasUnread) ? <FolderUnreadDot /> : null;
}

export function FolderListDot({
  allAccounts = false,
}: {
  allAccounts?: boolean;
}) {
  const { workspace, mailStore } = useApp();
  const { activeAccountId, mails, folderCounts } = mailStore;
  const unread = workspace.folders?.some(
    (folder) =>
      (allAccounts ||
        !activeAccountId ||
        folder.accountId === activeAccountId) &&
      countForFolder(mails, folder.id, folderCounts) > 0,
  );
  return unread ? <FolderUnreadDot /> : null;
}

export function ArchiveUnreadDot() {
  const { mailStore } = useApp();
  const { activeAccountId, mails, folderCounts } = mailStore;
  const unread =
    isWailsDesktop() && folderCounts
      ? folderCounts.archive > 0
      : mails.some(
          (mail) =>
            mail.folder === "archive" &&
            mail.unread &&
            (!activeAccountId || mail.accountId === activeAccountId),
        );
  return unread ? <FolderUnreadDot /> : null;
}
