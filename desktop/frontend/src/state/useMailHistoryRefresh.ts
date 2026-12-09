import {
  useCallback,
  useLayoutEffect,
  useRef,
  type Dispatch,
  type MutableRefObject,
  type SetStateAction,
} from "react";
import {
  mailApi,
  parseBackendError,
  type MailSearchQuery,
} from "../services/backendClient";
import type { MailItem } from "../types/mail";
import {
  fetchHistoryRefreshWindow,
  mergeHistoryRefreshWindow,
  planHistoryRefreshPages,
} from "./mailHistoryRefreshMerge";
import type { ScopedPageState } from "./mailPageState";
import { isWailsDesktop } from "./storageHelpers";

type QueryFn = (cursor?: string) => MailSearchQuery;

interface RefreshContext {
  seq: number;
  scope: QueryFn;
  revision: number;
}

interface InFlightRefresh extends RefreshContext {
  ticket: object;
}

interface UseMailHistoryRefreshParams {
  buildQuery: QueryFn;
  listSeqRef: MutableRefObject<number>;
  pagingRef: MutableRefObject<object | null>;
  activeQueryRef: MutableRefObject<QueryFn | null>;
  mailsRef: MutableRefObject<MailItem[]>;
  setMails: Dispatch<SetStateAction<MailItem[]>>;
  setTotalCount: Dispatch<SetStateAction<number>>;
  patchScopeState: (patch: Partial<Omit<ScopedPageState, "scope">>) => void;
  refreshCounts: () => Promise<void>;
  markListFresh: (scope: QueryFn, rev: number) => void;
  revisionRef: MutableRefObject<number>;
}

export function useMailHistoryRefresh({
  buildQuery,
  listSeqRef,
  pagingRef,
  activeQueryRef,
  mailsRef,
  setMails,
  setTotalCount,
  patchScopeState,
  refreshCounts,
  markListFresh,
  revisionRef,
}: UseMailHistoryRefreshParams) {
  const inFlightRef = useRef<InFlightRefresh | null>(null);
  const pendingRef = useRef<RefreshContext | null>(null);
  const latestExecuteRef = useRef<() => Promise<void>>(async () => undefined);

  const isCurrentContext = useCallback(
    (entry: RefreshContext | null): boolean =>
      entry !== null &&
      entry.seq === listSeqRef.current &&
      entry.scope === activeQueryRef.current &&
      entry.revision === revisionRef.current,
    [activeQueryRef, listSeqRef, revisionRef],
  );

  const executeRefresh = useCallback(async () => {
    if (
      !isWailsDesktop() ||
      activeQueryRef.current !== buildQuery ||
      isCurrentContext(inFlightRef.current) ||
      pagingRef.current
    ) {
      return;
    }

    const seq = listSeqRef.current;
    const rev = revisionRef.current;
    const ticket = {};
    const isValid = () =>
      seq === listSeqRef.current &&
      activeQueryRef.current === buildQuery &&
      rev === revisionRef.current &&
      pagingRef.current === ticket;

    inFlightRef.current = { ticket, seq, scope: buildQuery, revision: rev };
    pagingRef.current = ticket;
    void refreshCounts();

    try {
      const { targetPages } = planHistoryRefreshPages(mailsRef.current.length);
      const result = await fetchHistoryRefreshWindow({
        targetPages,
        buildQuery,
        listMessages: mailApi.listMessages,
        isValid,
      });
      if (!result) return;
      const { collected, lastPage } = result;

      const merged = mergeHistoryRefreshWindow(mailsRef.current, collected);
      mailsRef.current = merged;
      setMails((previous) => mergeHistoryRefreshWindow(previous, collected));
      setTotalCount(lastPage.totalCount);
      markListFresh(buildQuery, rev);
      patchScopeState({
        loaded: true,
        isRefreshing: false,
        listError: "",
        loadMoreError: "",
        nextCursor: lastPage.nextCursor,
        hasRemoteMore: lastPage.hasRemoteMore,
        remoteTotalCount: lastPage.remoteTotalCount,
      });
    } catch (err) {
      if (isValid()) {
        const message = parseBackendError(err).message;
        patchScopeState(
          mailsRef.current.length > 0
            ? { loadMoreError: message }
            : { loaded: true, isRefreshing: false, listError: message },
        );
      }
    } finally {
      if (inFlightRef.current?.ticket === ticket) inFlightRef.current = null;
      if (pagingRef.current === ticket) pagingRef.current = null;
      // 仅清理自身票据，绝不清除新范围/新代次的 pending，并在空闲时调度当前最新范围执行器。
      if (
        isCurrentContext(pendingRef.current) &&
        !isCurrentContext(inFlightRef.current) &&
        !pagingRef.current
      ) {
        pendingRef.current = null;
        void latestExecuteRef.current();
      }
    }
  }, [
    activeQueryRef,
    buildQuery,
    isCurrentContext,
    listSeqRef,
    mailsRef,
    markListFresh,
    pagingRef,
    patchScopeState,
    refreshCounts,
    revisionRef,
    setMails,
    setTotalCount,
  ]);

  useLayoutEffect(() => {
    latestExecuteRef.current = executeRefresh;
  }, [executeRefresh]);

  const refreshHistoryWindow = useCallback(async () => {
    if (!isWailsDesktop() || activeQueryRef.current !== buildQuery) return;
    if (isCurrentContext(inFlightRef.current) || pagingRef.current) {
      pendingRef.current = {
        seq: listSeqRef.current,
        scope: buildQuery,
        revision: revisionRef.current,
      };
      return;
    }
    await executeRefresh();
  }, [
    activeQueryRef,
    buildQuery,
    executeRefresh,
    isCurrentContext,
    listSeqRef,
    pagingRef,
    revisionRef,
  ]);

  const flushPendingHistoryRefresh = useCallback(() => {
    if (
      !isCurrentContext(pendingRef.current) ||
      isCurrentContext(inFlightRef.current) ||
      pagingRef.current
    ) {
      return;
    }
    pendingRef.current = null;
    void latestExecuteRef.current();
  }, [isCurrentContext, pagingRef]);

  return { refreshHistoryWindow, flushPendingHistoryRefresh };
}
