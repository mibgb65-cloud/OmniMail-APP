import {
  useCallback,
  useEffect,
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
  appendUniqueMails,
  mergeHistoryRefreshWindow,
  planHistoryRefreshPages,
} from "./mailHistoryRefreshMerge";
import type { ScopedPageState } from "./mailPageState";
import { isWailsDesktop } from "./storageHelpers";

type MailListPage = Awaited<ReturnType<typeof mailApi.listMessages>>;

interface UseMailHistoryRefreshParams {
  buildQuery: (cursor?: string) => MailSearchQuery;
  listSeqRef: MutableRefObject<number>;
  pagingRef: MutableRefObject<object | null>;
  activeQueryRef: MutableRefObject<
    ((cursor?: string) => MailSearchQuery) | null
  >;
  mailsRef: MutableRefObject<MailItem[]>;
  setMails: Dispatch<SetStateAction<MailItem[]>>;
  setTotalCount: Dispatch<SetStateAction<number>>;
  patchScopeState: (patch: Partial<Omit<ScopedPageState, "scope">>) => void;
  refreshCounts: () => Promise<void>;
  markListFresh: (
    scope: (cursor?: string) => MailSearchQuery,
    rev: number,
  ) => void;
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
  const inFlightRef = useRef(false);
  const pendingRef = useRef(false);

  useEffect(() => {
    return () => {
      pendingRef.current = false;
    };
  }, [buildQuery]);

  const executeRefresh = useCallback(async () => {
    while (true) {
      if (
        !isWailsDesktop() ||
        activeQueryRef.current !== buildQuery ||
        inFlightRef.current ||
        pagingRef.current
      ) {
        return;
      }

      const seq = listSeqRef.current;
      const ticket = {};
      const isValid = () =>
        seq === listSeqRef.current &&
        activeQueryRef.current === buildQuery &&
        pagingRef.current === ticket;
      inFlightRef.current = true;
      pagingRef.current = ticket;
      void refreshCounts();

      try {
        const { targetPages, exceededCap } = planHistoryRefreshPages(
          mailsRef.current.length,
        );
        const collected: MailItem[] = [];
        const seen = new Set<string>();
        let cursor = "";
        let lastPage: MailListPage | null = null;

        for (let i = 0; i < targetPages; i++) {
          const page = await mailApi.listMessages(buildQuery(cursor));
          if (!isValid()) {
            pendingRef.current = false;
            return;
          }
          lastPage = page;
          appendUniqueMails(collected, seen, page.items);
          if (!page.nextCursor || page.items.length === 0) break;
          cursor = page.nextCursor;
        }

        if (!lastPage || !isValid()) return;

        const shouldPreserveTail = exceededCap && Boolean(lastPage.nextCursor);
        const preview = mergeHistoryRefreshWindow(
          mailsRef.current,
          collected,
          shouldPreserveTail,
        );
        mailsRef.current = preview.items;
        setMails(
          (previous) =>
            mergeHistoryRefreshWindow(previous, collected, shouldPreserveTail)
              .items,
        );
        setTotalCount(lastPage.totalCount);
        markListFresh(buildQuery, revisionRef.current);
        patchScopeState({
          loaded: true,
          isRefreshing: false,
          listError: "",
          loadMoreError: "",
          remoteTotalCount: lastPage.remoteTotalCount,
          ...(preview.preservedTail
            ? {}
            : {
                nextCursor: lastPage.nextCursor,
                hasRemoteMore: lastPage.hasRemoteMore,
              }),
        });
      } catch (err) {
        if (
          seq === listSeqRef.current &&
          activeQueryRef.current === buildQuery
        ) {
          const message = parseBackendError(err).message;
          patchScopeState(
            mailsRef.current.length > 0
              ? { loadMoreError: message }
              : { loaded: true, isRefreshing: false, listError: message },
          );
        }
      } finally {
        inFlightRef.current = false;
        if (pagingRef.current === ticket) pagingRef.current = null;
      }

      if (
        !pendingRef.current ||
        seq !== listSeqRef.current ||
        activeQueryRef.current !== buildQuery ||
        pagingRef.current
      ) {
        return;
      }
      pendingRef.current = false;
    }
  }, [
    activeQueryRef,
    buildQuery,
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

  const refreshHistoryWindow = useCallback(async () => {
    if (!isWailsDesktop() || activeQueryRef.current !== buildQuery) return;
    if (inFlightRef.current || pagingRef.current) {
      pendingRef.current = true;
      return;
    }
    await executeRefresh();
  }, [activeQueryRef, buildQuery, executeRefresh, pagingRef]);

  const flushPendingHistoryRefresh = useCallback(() => {
    if (!pendingRef.current || inFlightRef.current || pagingRef.current) return;
    pendingRef.current = false;
    void executeRefresh();
  }, [executeRefresh, pagingRef]);

  return { refreshHistoryWindow, flushPendingHistoryRefresh };
}
