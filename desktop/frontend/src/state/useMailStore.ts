import { useCallback, useMemo, useState } from "react";
import { INITIAL_MAILS } from "../data/mails";
import type { FolderId, MailFilterTab, MailItem } from "../types/mail";
import {
  EMPTY_ADV_SEARCH,
  buildBackendSearchQuery,
  filterMailList,
  type AdvancedSearchCriteria,
} from "./mailFilter";
import { formatListScopeKey } from "./mailListLoadingPolicy";
import { useNotificationMailSelection } from "./useNotificationMailSelection";
import { previewMail } from "./mailReadingPolicy";
import { isWailsDesktop } from "./storageHelpers";
import { useMailLabels } from "./useMailLabels";
import { useMailMutations } from "./useMailMutations";
import { useMailPages } from "./useMailPages";
import { useMailReloadEffects } from "./useMailReloadEffects";
import { useMailReaderEffects } from "./useMailReaderEffects";
import { createMailScopeActions } from "./mailScopeActions";
import { resolveMailTab } from "./unreadScope";

export type { AdvancedSearchCriteria };

export function useMailStore(blockRemoteImages: boolean, listActive = true) {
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
  const buildQuery = useCallback(
    (cursor = "") =>
      buildBackendSearchQuery({ ...backfillCtx, activeAccountId }, cursor),
    [activeAccountId, backfillCtx],
  );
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
    mails,
    loaded,
    activeFolder,
    activeAccountId,
    activeLabelId,
    filterTab,
    searchQuery,
    advSearch,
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

  const filteredMails = isWailsDesktop()
    ? notification.visibleMails
    : filterMailList({
        mails,
        searchQuery,
        activeFolder,
        activeAccountId,
        activeLabelId,
        filterTab,
        advSearch,
        readInView: effects.readInView,
      });

  const selectedMail = notification.pinned
    ? filteredMails[0]
    : previewMail(
        isWailsDesktop() && !loaded ? [] : mails,
        filteredMails,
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
    clearRememberedRead();
    setCheckedIds([]);
    void labelActions.reloadLabels();
  }, [labelActions, clearNotification, clearRememberedRead, resetPages]);

  return {
    mails,
    setMails,
    ...pageFields,
    isInitialLoading: pageFields.isInitialLoading && !notification.pinned,
    notificationActions: notification.actions,
    listScopeKey: `${formatListScopeKey(activeAccountId, backfillCtx)}|${notification.scrollKey}`,
    refreshAfterMailDelta: effects.refreshAfterMailDelta,
    refreshUnreadView: effects.refreshUnreadView,
    resetMailState,
    filteredMails,
    selectedMail,
    explicitlyOpened: selectedMail?.id === selectedMailId,
    activeFolder,
    activeAccountId,
    activeLabelId,
    filterTab,
    setFilterTab,
    searchQuery,
    setSearchQuery,
    advSearch,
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
