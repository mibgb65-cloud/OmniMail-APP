import {
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react";
import {
  mailApi,
  parseBackendError,
  type MailSearchQuery,
} from "../services/backendClient";
import type { MailItem } from "../types/mail";
import {
  canBackfillRemoteFolder,
  type RemoteBackfillEligibility,
} from "./mailListBackfillPolicy";
import { mergeMailOtp } from "./mailOtpMerge";
import { isWailsDesktop } from "./storageHelpers";
import { useMailListArrivals } from "./useMailListArrivals";
import { useMailListSyncEffect } from "./useMailListSyncEffect";
import {
  emptyScopeState,
  useMailLoadMore,
  type ScopedPageState,
} from "./useMailLoadMore";
import { useMailScopedCounts } from "./useMailScopedCounts";

export function useMailPages(
  buildQuery: (cursor?: string) => MailSearchQuery,
  accountId: string | null,
  backfillCtx: RemoteBackfillEligibility,
  mails: MailItem[],
  setMails: Dispatch<SetStateAction<MailItem[]>>,
  listActive = true,
) {
  const [totalCount, setTotalCount] = useState(0);
  const [pageState, setPageState] = useState<ScopedPageState>();
  const [revision, setRevision] = useState(0);
  const listSeq = useRef(0);
  const paging = useRef<object | null>(null);
  const activeQuery = useRef<typeof buildQuery | null>(null);
  const revisionRef = useRef(revision);
  const mailsRef = useRef<MailItem[]>(mails);
  const markFreshRef = useRef<(scope: typeof buildQuery, rev: number) => void>(
    () => undefined,
  );
  useLayoutEffect(() => {
    mailsRef.current = mails;
    revisionRef.current = revision;
  }, [mails, revision]);

  const counts = useMailScopedCounts(buildQuery, accountId, activeQuery, mails);
  const { invalidateCounts, refreshCounts, resetCounts } = counts;

  const current =
    pageState?.scope === buildQuery ? pageState : emptyScopeState(buildQuery);
  const isInitialLoading = isWailsDesktop() && !current.loaded;
  const canAutoBackfill = canBackfillRemoteFolder(backfillCtx, false);
  const canManualBackfill = canBackfillRemoteFolder(backfillCtx, true);

  const patchScopeState = useCallback(
    (patch: Partial<Omit<ScopedPageState, "scope">>) => {
      setPageState((prev) => {
        const base =
          prev?.scope === buildQuery ? prev : emptyScopeState(buildQuery);
        return { ...base, ...patch, scope: buildQuery };
      });
    },
    [buildQuery],
  );

  const invalidateRequests = useCallback(() => {
    listSeq.current++;
    invalidateCounts();
    paging.current = null;
  }, [invalidateCounts]);

  const reloadMessages = useCallback(
    async (retryFromEmpty = false) => {
      if (!isWailsDesktop() || activeQuery.current !== buildQuery) return;
      const seq = ++listSeq.current;
      paging.current = null;
      setPageState((prev) => {
        if (retryFromEmpty) return emptyScopeState(buildQuery);
        if (prev?.scope === buildQuery && prev.loaded) {
          return { ...prev, isRefreshing: true, listError: "" };
        }
        return prev;
      });
      void refreshCounts();
      try {
        const page = await mailApi.listMessages(buildQuery());
        if (seq !== listSeq.current) return;
        setMails((previous) => mergeMailOtp(previous, page.items));
        setTotalCount(page.totalCount);
        markFreshRef.current(buildQuery, revisionRef.current);
        setPageState({
          ...emptyScopeState(buildQuery),
          loaded: true,
          nextCursor: page.nextCursor,
          hasRemoteMore: page.hasRemoteMore,
          remoteTotalCount: page.remoteTotalCount,
        });
      } catch (err) {
        if (seq !== listSeq.current) return;
        patchScopeState({
          loaded: true,
          isRefreshing: false,
          listError: parseBackendError(err).message,
        });
      }
    },
    [buildQuery, patchScopeState, refreshCounts, setMails],
  );

  const listArrivals = useMailListArrivals(
    buildQuery,
    revision,
    reloadMessages,
  );

  useLayoutEffect(() => {
    activeQuery.current = buildQuery;
    return () => {
      activeQuery.current = null;
      invalidateRequests();
    };
  }, [buildQuery, revision, invalidateRequests]);

  const { markListStale, markListFresh } = useMailListSyncEffect({
    buildQuery,
    searchQuery: backfillCtx.searchQuery,
    revision,
    listActive,
    reloadMessages,
    refreshCounts,
  });
  useLayoutEffect(() => {
    markFreshRef.current = markListFresh;
  }, [markListFresh]);

  const loadMore = useMailLoadMore({
    buildQuery,
    accountId,
    backfillCtx,
    nextCursor: current.nextCursor,
    hasRemoteMore: current.hasRemoteMore,
    loadMoreError: current.loadMoreError,
    listSeqRef: listSeq,
    pagingRef: paging,
    activeQueryRef: activeQuery,
    mailsRef,
    setMails,
    setTotalCount,
    patchScopeState,
    refreshCounts,
  });

  const resetPages = useCallback(
    (clearCounts = false) => {
      invalidateRequests();
      if (clearCounts) resetCounts();
      setPageState(undefined);
      setTotalCount(0);
      setRevision((value) => value + 1);
    },
    [invalidateRequests, resetCounts],
  );

  const { scope: _scope, ...scopedFields } = current;
  void _scope;
  return {
    listArrivals,
    folderCounts: counts.folderCounts,
    labelCounts: counts.labelCounts,
    setLabelCounts: counts.setLabelCounts,
    totalCount,
    ...scopedFields,
    isInitialLoading,
    hasMore: Boolean(current.nextCursor),
    canAutoBackfill,
    canManualBackfill,
    loadMore,
    reloadMessages,
    refreshCounts,
    markListStale,
    resetPages,
  };
}
