import type { FolderId, MailItem, MarkAllReadScope } from "../types/mail";
export const folderTitleKey = (folder: FolderId) =>
  folder === "inbox" ? "sidebar.unifiedInbox" : (`sidebar.${folder}` as const);

export const MARK_ALL_READ_CONFIRM_THRESHOLD = 50;
export function matchesUnreadScope(m: MailItem, s: MarkAllReadScope) {
  if (s.mailIds && !s.mailIds.includes(m.id)) return false;
  if (
    !m.unread ||
    ["drafts", "outbox", "scheduled"].includes(m.folder) ||
    (s.accountId && s.accountId !== m.accountId)
  )
    return false;
  if (s.labelId || !s.folder || s.folder === "all" || s.folder === "starred") {
    return (
      m.folder !== "trash" &&
      m.folder !== "spam" &&
      (s.labelId
        ? m.labels.includes(s.labelId)
        : s.folder !== "starred" || m.starred)
    );
  }
  return s.folder === m.folder;
}
