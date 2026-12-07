import { useCallback, useState } from "react";
import type { MailSearchQuery } from "../services/backendClient";
import type { MailItem } from "../types/mail";
import {
  hasHistoryDelta,
  isHistoryDeltaRelevantToScope,
  type HistoryFoldersByAccount,
  type MailDeltaMeta,
} from "./historyMailDelta";
import {
  hasActiveSearchCriteria,
  type RemoteBackfillEligibility,
} from "./mailListBackfillPolicy";
import { shouldReloadOnMailDelta } from "./mailReadingPolicy";
import { isWailsDesktop } from "./storageHelpers";

export function useMailReloadEffects({
  buildQuery,
  activeAccountId,
  backfillCtx,
  mails,
  listActive = true,
  markListStale,
  deferMailDelta,
  refreshCounts,
  reloadMessages,
  refreshHistoryWindow,
}: {
  buildQuery: (cursor?: string) => MailSearchQuery;
  activeAccountId: string | null;
  backfillCtx: RemoteBackfillEligibility;
  mails: MailItem[];
  listActive?: boolean;
  markListStale?: () => void;
  deferMailDelta: (
    addedIds: readonly string[],
    mails: MailItem[],
    wouldReload: boolean,
  ) => boolean;
  refreshCounts: () => Promise<void>;
  reloadMessages: () => Promise<void>;
  refreshHistoryWindow: () => Promise<void>;
}) {
  const { filterTab } = backfillCtx;
  const [demoRead, setDemoRead] = useState<{
    scope: typeof buildQuery;
    ids: Set<string>;
  }>();
  const clearRememberedRead = useCallback(() => setDemoRead(undefined), []);
  const rememberRead = useCallback(
    (ids: string[]) => {
      if (isWailsDesktop() || filterTab !== "unread") return;
      setDemoRead((previous) => ({
        scope: buildQuery,
        ids: new Set([
          ...(previous?.scope === buildQuery ? previous.ids : []),
          ...ids,
        ]),
      }));
    },
    [buildQuery, filterTab],
  );

  const refreshAfterMailDelta = (
    addedIds: readonly string[] = [],
    historyByAccount?: HistoryFoldersByAccount,
    meta?: MailDeltaMeta,
  ) => {
    if (!listActive) {
      markListStale?.();
      void refreshCounts();
      return;
    }
    const wouldReload = shouldReloadOnMailDelta(filterTab);
    const hasHistory = hasHistoryDelta(historyByAccount);
    const hasNormalDelta = meta
      ? meta.hasNormalDelta
      : addedIds.length > 0 || !hasHistory;
    const historyRelevant =
      hasHistory &&
      isHistoryDeltaRelevantToScope(historyByAccount, {
        activeAccountId,
        activeFolder: backfillCtx.activeFolder,
        activeLabelId: backfillCtx.activeLabelId,
        advAccountId: backfillCtx.advSearch.accountId,
        hasSearchCriteria: hasActiveSearchCriteria(
          backfillCtx.searchQuery,
          backfillCtx.advSearch,
        ),
      });

    if (!wouldReload) {
      if (addedIds.length > 0) {
        deferMailDelta(addedIds, mails, false);
      }
      if (historyRelevant) markListStale?.();
      void refreshCounts();
      return;
    }

    if (historyRelevant) {
      if (addedIds.length > 0) {
        deferMailDelta(addedIds, mails, false);
      }
      void refreshHistoryWindow();
      return;
    }

    if (hasHistory && !hasNormalDelta) {
      void refreshCounts();
      return;
    }

    if (deferMailDelta(addedIds, mails, wouldReload)) {
      void refreshCounts();
    } else {
      void reloadMessages();
    }
  };

  const refreshUnreadView = useCallback(() => {
    if (filterTab !== "unread") return;
    clearRememberedRead();
    void reloadMessages();
  }, [filterTab, clearRememberedRead, reloadMessages]);

  return {
    readInView: demoRead?.scope === buildQuery ? demoRead.ids : undefined,
    rememberRead,
    clearRememberedRead,
    refreshAfterMailDelta,
    refreshUnreadView,
  };
}
