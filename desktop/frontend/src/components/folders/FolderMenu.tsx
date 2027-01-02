import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { folderPath, type CloudFolder } from "../../state/cloudFolders";
import { ActionMenu, type ActionMenuEntry } from "../common/ActionMenu";

interface Props {
  folder: CloudFolder;
  anchor: { x: number; y: number };
  unread: number;
  hasChildren: boolean;
  onClose: () => void;
}

export function FolderMenu({
  folder,
  anchor,
  unread,
  hasChildren,
  onClose,
}: Props) {
  const { workspace, mailImportStore, requestMarkAllRead } = useApp();
  const { t } = useI18n();
  const { accountId, id: folderId, selectable } = folder;
  const { setOverlay } = workspace;
  const items: ActionMenuEntry[] = [
    {
      icon: "plus",
      label: t("folders.sub"),
      disabled: !folder.canCreate,
      onSelect: () =>
        setOverlay({ type: "create-folder", accountId, parentId: folderId }),
    },
  ];
  if (!folder.localOnly) {
    items.push({
      icon: "rule",
      label: t("folders.newRule"),
      disabled: !selectable,
      onSelect: () =>
        setOverlay({ type: "rule-editor", seed: { accountId, folderId } }),
    });
  }
  const prefix = folderPath(folder) + " / ";
  const pending =
    folder.localOnly ||
    folder.hasLocalImports ||
    (hasChildren &&
      workspace.folders.some(
        (f) =>
          f.accountId === accountId &&
          (f.localOnly || f.hasLocalImports) &&
          folderPath(f).startsWith(prefix),
      ));
  if (
    pending &&
    selectable &&
    workspace.accounts.some((a) => a.id === accountId && a.protocol === "imap")
  ) {
    items.push({
      icon: "upload",
      label: t("mailImport.syncToMailbox"),
      disabled: mailImportStore.isActive,
      onSelect: () => setOverlay({ type: "sync-folder", accountId, folderId }),
    });
  }
  items.push(
    {
      icon: "checkCheck",
      label: t("sidebar.markFolderReadMenu"),
      disabled: !unread,
      onSelect: () =>
        void requestMarkAllRead(
          { folder: folderId },
          unread,
          folderPath(folder),
        ),
    },
    { type: "divider" },
    {
      icon: "pencil",
      label: t("folders.rename"),
      disabled: !selectable,
      onSelect: () =>
        setOverlay({ type: "manage-folder", folderId, remove: false }),
    },
    {
      icon: "trash",
      label: t("folders.remove"),
      danger: true,
      disabled: !selectable || hasChildren,
      onSelect: () =>
        setOverlay({ type: "manage-folder", folderId, remove: true }),
    },
  );
  return <ActionMenu {...anchor} onClose={onClose} items={items} />;
}
