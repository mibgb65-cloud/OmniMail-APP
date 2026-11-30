import { useCallback, useState } from "react";
import type { MailSearchQuery } from "../services/backendClient";
import type { MailFilterTab, MailItem } from "../types/mail";
import { shouldReloadOnMailDelta } from "./mailReadingPolicy";
import { isWailsDesktop } from "./storageHelpers";

export function useMailReloadEffects({
  buildQuery,
  filterTab,
  mails,
  deferMailDelta,
  refreshCounts,
  reloadMessages,
}: {
  buildQuery: (cursor?: string) => MailSearchQuery;
  filterTab: MailFilterTab;
  mails: MailItem[];
  deferMailDelta: (
    addedIds: readonly string[],
    mails: MailItem[],
    wouldReload: boolean,
  ) => boolean;
  refreshCounts: () => Promise<void>;
  reloadMessages: () => Promise<void>;
}) {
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
  const refreshAfterMailDelta = (addedIds: readonly string[] = []) => {
    const wouldReload = shouldReloadOnMailDelta(filterTab);
    if (deferMailDelta(addedIds, mails, wouldReload) || !wouldReload)
      void refreshCounts();
    else void reloadMessages();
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
