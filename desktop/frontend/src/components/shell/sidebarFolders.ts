import { t as defaultT, type TranslationKey } from "../../i18n";
import { isWailsDesktop } from "../../state/storageHelpers";
import type { FolderId, MailItem } from "../../types/mail";
import type { IconName } from "../common/Icon";

export interface MainFolderItem {
  id: FolderId;
  label: string;
  icon: IconName;
  shortcut?: string;
}

const FOLDER_DEFS: readonly [FolderId, TranslationKey, IconName, string][] = [
  ["inbox", "sidebar.unifiedInbox", "inbox", "G I"],
  ["starred", "sidebar.starred", "star", "G S"],
  ["snoozed", "sidebar.snoozed", "clock", "G L"],
  ["sent", "sidebar.sent", "send", "G T"],
  ["drafts", "sidebar.drafts", "documentText", "G D"],
  ["archive", "sidebar.archive", "archive", "G A"],
];

export function getMainFolders(
  translate: (key: TranslationKey) => string = defaultT,
): MainFolderItem[] {
  return FOLDER_DEFS.map(([id, key, icon, shortcut]) => ({
    id,
    label: translate(key),
    icon,
    shortcut,
  }));
}

export const MAIN_FOLDERS = getMainFolders();
export const mainFolders = MAIN_FOLDERS;

export function countForFolder(
  mails: MailItem[],
  folder: FolderId,
  folderCounts?: Record<string, number>,
): number {
  if (["sent", "archive", "spam", "trash"].includes(folder)) return 0;
  if (isWailsDesktop() && folderCounts) {
    return folderCounts[folder] ?? 0;
  }
  if (folder === "inbox" || folder.startsWith("imap:")) {
    return mails.filter((m) => m.folder === folder && m.unread).length;
  }
  if (folder === "starred") {
    return mails.filter((m) => m.starred && m.folder !== "trash").length;
  }
  if (
    folder === "snoozed" ||
    folder === "drafts" ||
    folder === "outbox" ||
    folder === "scheduled"
  ) {
    return mails.filter((m) => m.folder === folder).length;
  }
  return 0;
}
