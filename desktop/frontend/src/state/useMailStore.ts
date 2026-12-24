import { useCallback, useMemo, useState } from "react";
import { INITIAL_MAILS } from "../data/mails";
import type { FolderId, MailFilterTab, MailItem } from "../types/mail";
import { EMPTY_ADV_SEARCH, type AdvancedSearchCriteria } from "./mailFilter";
import { formatListScopeKey } from "./mailListLoadingPolicy";
import { useNotificationMailSelection } from "./useNotificationMailSelection";
import { isWailsDesktop } from "./storageHelpers";
import { useMailLabels } from "./useMailLabels";
import { useMailMutations } from "./useMailMutations";
import { useMailPages } from "./useMailPages";
import { useMailReloadEffects } from "./useMailReloadEffects";
import { useMailReaderEffects, visibleSelection } from "./useMailReaderEffects";
import { createMailScopeActions } from "./mailScopeActions";
import { resolveMailTab } from "./unreadScope";
import { useSenderGroups } from "./useSenderGroups";

export type { AdvancedSearchCriteria };

export function useMailStore(
  blockRemoteImages: boolean,
  listActive = true,
  profile = "",
) {
  const [mails, setMails] = useState<MailItem[]>(() =>
    isWailsDesktop() ? [] : INITIAL_MAILS,
  );
  const [activeFolder, setActiveFolder] = useState<FolderId>("inbox");
  const [activeAccountId, setActiveAccountId] = useState<string | null>(null);
  const [activeLabelId, setActiveLabelId] = useState<string | null>(null);
  const [tab, setFilterTab] = useState<MailFilterTab>("all");
  const filterTab = resolveMailTab(tab, activeFolder, activeLabelId);
  const [searchQuery, setSearchQuery] = useState("");
  const [advSearch, setAdvSearch] =
    useState<AdvancedSearchCriteria>(EMPTY_ADV_SEARCH);
  const [selectedMailId, setSelectedMailId] = useState<string>(() =>
    isWailsDesktop() ? "" : "mail-1",
  );
  const [checkedIds, setCheckedIds] = useState<string[]>([]);

  const backfillCtx = useMemo(
    () => ({ activeFolder, activeLabelId, filterTab, searchQuery, advSearch }),
    [activeFolder, activeLabelId, advSearch, filterTab, searchQuery],
  );
  const senderGroups = useSenderGroups(
    profile,
    activeAccountId,
    backfillCtx,
    setCheckedIds,
  );
  const { buildQuery, close: clearFocus } = senderGroups;
  const {
    listArrivals: { deferMailDelta, ...listScroll },
    loaded,
    refreshCounts,
    markListStale,
    setLabelCounts,
    resetPages,
    ...pageFields
  } = useMailPages(
    buildQuery,
    activeAccountId,
    backfillCtx,
    mails,
    setMails,
    listActive,
  );
  const labelActions = useMailLabels(
    mails,
    setMails,
    setActiveLabelId,
    setLabelCounts,
    refreshCounts,
  );
  const { reloadMessages, refreshHistoryWindow } = pageFields;
  const effects = useMailReloadEffects({
    buildQuery,
    activeAccountId,
    backfillCtx,
    mails,
    listActive,
    markListStale,
    deferMailDelta,
    refreshCounts,
    reloadMessages,
    refreshHistoryWindow,
  });
  const { clearRememberedRead } = effects;
  const notification = useNotificationMailSelection({
    clearFocus,
    mails,
    loaded,
    ...backfillCtx,
    activeAccountId,
    selectedMailId,
    setActiveFolder,
    setActiveAccountId,
    setActiveLabelId,
    setFilterTab,
    setSearchQuery,
    setAdvSearch,
    setSelectedMailId,
    setCheckedIds,
    setMails,
    resetPages,
    reloadMessages,
  });
  const clearNotification = notification.clear;

  const { filteredMails, selectedMail } = visibleSelection(
    { ...backfillCtx, mails, activeAccountId, readInView: effects.readInView },
    notification,
    senderGroups,
    selectedMailId,
  );
  useMailReaderEffects(
    notification.pinned ? null : selectedMail,
    blockRemoteImages,
    setMails,
  );
  const mutations = useMailMutations(
    mails,
    setMails,
    setCheckedIds,
    setSelectedMailId,
    activeFolder,
    refreshCounts,
    effects.rememberRead,
  );

  const resetMailState = useCallback(() => {
    setMails(isWailsDesktop() ? [] : INITIAL_MAILS);
    resetPages(true);
    setActiveFolder("inbox");
    setActiveAccountId(null);
    setActiveLabelId(null);
    setSearchQuery("");
    setFilterTab("all");
    setAdvSearch(EMPTY_ADV_SEARCH);
    setSelectedMailId("");
    clearNotification();
    clearFocus();
    clearRememberedRead();
    setCheckedIds([]);
    void labelActions.reloadLabels();
  }, [
    labelActions,
    clearNotification,
    clearFocus,
    clearRememberedRead,
    resetPages,
  ]);

  return {
    mails,
    setMails,
    ...pageFields,
    isInitialLoading: pageFields.isInitialLoading && !notification.pinned,
    notificationActions: notification.actions,
    listScopeKey: `${formatListScopeKey(activeAccountId, backfillCtx)}|${notification.scrollKey}|${JSON.stringify(senderGroups.focus)}`,
    senderGroups: {
      ...senderGroups,
      open: (mail: MailItem) => {
        clearNotification();
        senderGroups.open(mail);
      },
    },
    refreshAfterMailDelta: effects.refreshAfterMailDelta,
    refreshUnreadView: effects.refreshUnreadView,
    resetMailState,
    filteredMails,
    selectedMail,
    explicitlyOpened: selectedMail?.id === selectedMailId,
    ...backfillCtx,
    activeAccountId,
    setFilterTab,
    setSearchQuery,
    setAdvSearch,
    resetAdvSearch: () => setAdvSearch(EMPTY_ADV_SEARCH),
    listScope: buildQuery,
    listScroll,
    checkedIds,
    ...createMailScopeActions({
      setActiveFolder,
      setFilterTab,
      setActiveAccountId,
      setActiveLabelId,
      setSearchQuery,
      setCheckedIds,
    }),
    ...mutations,
    ...labelActions,
  };
}
