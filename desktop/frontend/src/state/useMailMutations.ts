import { useCallback, type Dispatch, type SetStateAction } from "react";
import { mailApi } from "../services/backendClient";
import type { FolderId, MailItem, MarkAllReadScope } from "../types/mail";
import { notifyDraftMailIdsEvicted } from "./draftEviction";
import { openedUnreadId } from "./mailReadingPolicy";
import { isWailsDesktop } from "./storageHelpers";

export function useMailMutations(
  mails: MailItem[],
  setMails: Dispatch<SetStateAction<MailItem[]>>,
  setCheckedIds: Dispatch<SetStateAction<string[]>>,
  setSelectedMailId: Dispatch<SetStateAction<string>>,
  activeFolder: FolderId,
  refreshCounts: () => Promise<void>,
  rememberRead: (ids: string[]) => void,
) {
  const toggleStar = useCallback(
    (mailIds: string[]) => {
      const first = mails.find((m) => mailIds.includes(m.id));
      const nextStar = !first?.starred;
      setMails((prev) =>
        prev.map((m) =>
          mailIds.includes(m.id) ? { ...m, starred: nextStar } : m,
        ),
      );
      void mailApi.toggleStar(mailIds, nextStar).then(() => refreshCounts());
    },
    [mails, refreshCounts, setMails],
  );

  const markRead = useCallback(
    (mailIds: string[], unread: boolean) => {
      return mailApi
        .markRead(mailIds, !unread)
        .then(() => {
          if (!unread) rememberRead(mailIds);
          const changed = new Set(mailIds);
          setMails((prev) =>
            prev.map((m) => {
              if (!changed.has(m.id) || m.unread === unread) return m;
              if (!m.senderGroup) return { ...m, unread };
              const count = m.senderGroup.unread + (unread ? 1 : -1);
              return {
                ...m,
                unread,
                senderGroup: { ...m.senderGroup, unread: count },
              };
            }),
          );
          if (isWailsDesktop()) void refreshCounts();
          return true;
        })
        .catch(() => false);
    },
    [refreshCounts, rememberRead, setMails],
  );

  const applyMove = useCallback(
    (mailIds: string[], target: FolderId, extra?: Partial<MailItem>) => {
      if (target !== "drafts") notifyDraftMailIdsEvicted(mailIds);
      setMails((prev) =>
        isWailsDesktop() && target !== activeFolder
          ? prev.filter((m) => !mailIds.includes(m.id))
          : prev.map((m) =>
              mailIds.includes(m.id) ? { ...m, folder: target, ...extra } : m,
            ),
      );
      setCheckedIds((prev) => prev.filter((id) => !mailIds.includes(id)));
    },
    [activeFolder, setCheckedIds, setMails],
  );
  const moveMails = useCallback(
    (ids: string[], target: FolderId, extra?: Partial<MailItem>) => {
      applyMove(ids, target, extra);
      if (target !== "snoozed")
        void mailApi.moveToFolder(ids, target).then(() => refreshCounts());
    },
    [applyMove, refreshCounts],
  );
  const moveToFolder = useCallback(
    async (ids: string[], target: FolderId) => {
      await mailApi.moveToFolder(ids, target);
      applyMove(ids, target);
      void refreshCounts();
    },
    [applyMove, refreshCounts],
  );

  const permanentDelete = useCallback(
    (mailIds: string[]) => {
      notifyDraftMailIdsEvicted(mailIds);
      setMails((prev) => prev.filter((m) => !mailIds.includes(m.id)));
      setCheckedIds((prev) => prev.filter((id) => !mailIds.includes(id)));
      void mailApi.deletePermanently(mailIds).then(() => refreshCounts());
    },
    [refreshCounts, setCheckedIds, setMails],
  );

  const emptyTrash = useCallback(() => {
    notifyDraftMailIdsEvicted(
      mails.filter((m) => m.folder === "trash").map((m) => m.id),
    );
    setMails((prev) => prev.filter((m) => m.folder !== "trash"));
    setCheckedIds([]);
    void mailApi.emptyTrash().then(() => refreshCounts());
  }, [mails, refreshCounts, setCheckedIds, setMails]);

  const updateMail = useCallback(
    (id: string, patch: Partial<MailItem>) =>
      setMails((p) => p.map((m) => (m.id === id ? { ...m, ...patch } : m))),
    [setMails],
  );

  const addMail = useCallback(
    (item: MailItem) => {
      setMails((p) => [item, ...p.filter((mail) => mail.id !== item.id)]);
      setSelectedMailId(item.id);
      if (item.unread) markRead([item.id], false);
    },
    [markRead, setMails, setSelectedMailId],
  );

  const toggleChecked = useCallback(
    (id: string) =>
      setCheckedIds((p) =>
        p.includes(id) ? p.filter((x) => x !== id) : [...p, id],
      ),
    [setCheckedIds],
  );

  const clearChecked = useCallback(() => setCheckedIds([]), [setCheckedIds]);
  const openMail = useCallback(
    (id: string) => {
      setSelectedMailId(id);
      const unreadId = openedUnreadId(mails, id);
      if (unreadId) markRead([unreadId], false);
    },
    [mails, markRead, setSelectedMailId],
  );

  return {
    async markAllReadInScope(scope: MarkAllReadScope) {
      const res = await mailApi.markAllRead(scope, mails);
      const ids = new Set(res.mailIds);
      rememberRead(res.mailIds);
      setMails((prev) =>
        prev.map((m) => (ids.has(m.id) ? { ...m, unread: false } : m)),
      );
      await refreshCounts();
      return res;
    },
    openMail,
    toggleChecked,
    clearChecked,
    toggleStar,
    markRead,
    moveMails,
    moveToFolder,
    permanentDelete,
    emptyTrash,
    updateMail,
    addMail,
  };
}
