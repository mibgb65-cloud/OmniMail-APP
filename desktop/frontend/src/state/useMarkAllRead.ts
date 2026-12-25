import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { isWailsDesktop } from "./storageHelpers";
import { parseBackendError } from "../services/errorParser";
import { t } from "../i18n";
import { mailApi } from "../services/mailApi";
import type { MarkAllReadScope } from "../types/mail";
import { folderTitleKey, MARK_ALL_READ_CONFIRM_THRESHOLD } from "./unreadScope";
import { EMPTY_ADV_SEARCH } from "./mailFilter";
import type { useMailStore } from "./useMailStore";
import type { useWorkspaceStore } from "./useWorkspaceStore";
import type { useToasts } from "./useToasts";

type MailStore = ReturnType<typeof useMailStore>;
type Workspace = ReturnType<typeof useWorkspaceStore>;
type ToastStore = ReturnType<typeof useToasts>;
export function useMarkAllRead(w: Workspace, m: MailStore, toasts: ToastStore) {
  const profile = w.activeProfileId;
  const guard = useRef(profile);
  useLayoutEffect(() => {
    guard.current = profile;
    return () => {
      guard.current = "";
    };
  }, [profile]);
  const scope: MarkAllReadScope = {
    accountId: m.activeAccountId ?? undefined,
    folder: m.activeFolder,
    labelId: m.activeLabelId ?? undefined,
  };
  const filtered = Boolean(
    m.senderGroups?.focus ||
    m.searchQuery.trim() ||
    m.filterTab === "attachments" ||
    m.filterTab === "starred" ||
    JSON.stringify(m.advSearch) !== JSON.stringify(EMPTY_ADV_SEARCH),
  );
  const { listScope } = m;
  const view = useMemo(
    () => (filtered && isWailsDesktop() ? listScope() : undefined),
    [filtered, listScope],
  );
  if (filtered) {
    if (view) scope.view = view;
    else
      scope.mailIds = m.filteredMails
        .filter((mail) => mail.unread)
        .map((mail) => mail.id);
    if (scope.folder === "inbox") scope.folder = "all";
  }
  const key = JSON.stringify([profile, scope]);
  const [count, setCount] = useState({ key: "", value: 0 });
  const supported =
    (Boolean(m.activeLabelId) ||
      !["drafts", "outbox", "scheduled"].includes(m.activeFolder)) &&
    w.screen === "mail";
  const { mails, folderCounts } = m;
  const accountsUnread = w.accounts.reduce((sum, a) => sum + a.unreadCount, 0);
  useEffect(() => {
    let active = true;
    if (supported)
      void mailApi
        .countUnreadInScope(JSON.parse(key)[1], mails)
        .then((value) => {
          if (active) setCount({ key, value });
        })
        .catch(() => {
          if (active) setCount({ key, value: 0 });
        });
    return () => {
      active = false;
    };
  }, [supported, mails, folderCounts, accountsUnread, key]);
  const fail = () =>
    toasts.pushToast({ tone: "warning", title: t("toasts.actionFailed") });
  const confirm = (s: MarkAllReadScope, targetLabel: string) =>
    w.setOverlay({
      type: "danger-confirm",
      kind: "mark-all-read",
      markAllScope: s,
      targetLabel,
      targetId: profile,
    });
  const executeMarkAllRead = async (
    s: MarkAllReadScope,
    smallScopeLabel?: string,
  ) => {
    if (guard.current !== profile) return;
    try {
      const res = await m.markAllReadInScope({
        ...s,
        profileId: profile,
        smallOnly: smallScopeLabel !== undefined,
      });
      if (!res.updatedCount || guard.current !== profile) return;
      if (isWailsDesktop() && m.filterTab === "unread") m.refreshUnreadView();
      else if (m.senderGroups?.enabled.length) void m.refreshHistoryWindow();
      void w.refreshProfilesAndAccounts().catch(() => undefined);
      toasts.pushToast(
        {
          tone: "info",
          title: t("toasts.markedAllReadCount", { count: res.updatedCount }),
          detail: t("toasts.undoMarkAllReadDetail"),
          actionLabel: t("common.undo"),
          onAction: async () => {
            if (guard.current !== profile) return;
            if (!(await m.markRead(res.mailIds, true))) {
              fail();
              return;
            }
            if (guard.current !== profile) return;
            void w.refreshProfilesAndAccounts().catch(() => undefined);
            if (isWailsDesktop() && m.filterTab === "unread")
              m.refreshUnreadView();
            else if (m.senderGroups?.enabled.length)
              void m.refreshHistoryWindow();
            toasts.pushToast({
              tone: "info",
              title: t("toasts.restoredUnreadCount", {
                count: res.updatedCount,
              }),
            });
          },
        },
        6000,
      );
    } catch (err) {
      if (guard.current !== profile) return;
      if (
        smallScopeLabel !== undefined &&
        parseBackendError(err).code === "ERR_MARK_ALL_CONFIRM"
      ) {
        confirm(s, smallScopeLabel);
        return;
      }
      fail();
    }
  };
  const requestMarkAllRead = async (
    s: MarkAllReadScope,
    unread: number,
    targetLabel: string,
  ) => {
    if (unread <= 0) return;
    try {
      // 列表可能分页，菜单打开后也可能又收信；以实际作用域计数判断确认阈值。
      const n = await mailApi.countUnreadInScope(s, mails);
      if (!n || guard.current !== profile) return;
      if (n > MARK_ALL_READ_CONFIRM_THRESHOLD) {
        confirm(s, targetLabel);
        return;
      }
      await executeMarkAllRead(s, targetLabel);
    } catch {
      fail();
    }
  };
  const scopeUnreadCount = supported && count.key === key ? count.value : 0;
  const label = m.senderGroups?.focus
    ? [m.senderGroups.focus.name, m.senderGroups.focus.email]
        .filter(Boolean)
        .join(" ")
    : m.searchQuery.trim()
      ? t("mailList.searchTitle", { query: m.searchQuery.trim() })
      : (m.labels.find((l) => l.id === m.activeLabelId)?.name ??
        w.folders?.find((f) => f.id === m.activeFolder)?.path ??
        t(folderTitleKey(m.activeFolder)));
  const requestCurrentMarkAllRead = () => {
    if (!supported || w.leftNavOpen) return;
    return requestMarkAllRead(scope, scopeUnreadCount, label);
  };
  return {
    scopeUnreadCount,
    requestMarkAllRead,
    executeMarkAllRead,
    requestCurrentMarkAllRead,
    markAllScopeLabel: label,
  };
}
