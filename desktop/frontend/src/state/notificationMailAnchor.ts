import type { FolderId, MailItem } from "../types/mail";
import { EMPTY_ADV_SEARCH, type AdvancedSearchCriteria } from "./mailFilter";

const mailFolders: readonly FolderId[] = [
  "inbox",
  "snoozed",
  "sent",
  "drafts",
  "archive",
  "outbox",
  "scheduled",
  "spam",
  "trash",
];

export function notificationFolder(folder?: FolderId): FolderId {
  return folder && (mailFolders.includes(folder) || folder.startsWith("imap:"))
    ? folder
    : "inbox";
}

export function isUnfilteredSearch(search: AdvancedSearchCriteria) {
  return (
    Object.keys(EMPTY_ADV_SEARCH) as (keyof AdvancedSearchCriteria)[]
  ).every((key) => search[key] === EMPTY_ADV_SEARCH[key]);
}

export function withNotificationAnchor(
  mails: MailItem[],
  item?: MailItem,
): MailItem[] {
  if (!item) return mails;
  const listItem = mails.find((row) => row.id === item.id);
  // 后续正常列表刷新可以更新状态；已获取的完整正文仍用于即时展示。
  const detail = listItem
    ? {
        ...item,
        ...listItem,
        messages: item.messages,
        rawHeaders: item.rawHeaders,
      }
    : item;
  return [detail, ...mails.filter((row) => row.id !== item.id)];
}
