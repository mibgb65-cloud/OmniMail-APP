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

type MailListPage = Awaited<ReturnType<typeof mailApi.listMessages>>;
import { mergeMailOtp } from "./mailOtpMerge";
import { isWailsDesktop } from "./storageHelpers";
import type { ScopedPageState } from "./useMailLoadMore";

const PAGE_SIZE = 50;
const MAX_HISTORY_REFRESH_PAGES = 20;

interface UseMailHistoryRefreshParams {
  buildQuery: (cursor?: string) => MailSearchQuery;
  listSeqRef: MutableRefObject<number>;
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

  return useCallback(async () => {
    if (!isWailsDesktop() || activeQueryRef.current !== buildQuery) return;
    if (inFlightRef.current) {
      pendingRef.current = true;
      return;
    }

    const run = async (): Promise<void> => {
      if (!isWailsDesktop() || activeQueryRef.current !== buildQuery) return;
      inFlightRef.current = true;
      const seq = listSeqRef.current;
      void refreshCounts();

      try {
        const loadedCount = mailsRef.current.length;
        const targetPages = Math.min(
          MAX_HISTORY_REFRESH_PAGES,
          Math.max(1, Math.ceil(loadedCount / PAGE_SIZE)),
        );
        const collected: MailItem[] = [];
        const seen = new Set<string>();
        let cursor = "";
        let lastPage: MailListPage | null = null;

        for (let i = 0; i < targetPages; i++) {
          const page = await mailApi.listMessages(buildQuery(cursor));
          if (
            seq !== listSeqRef.current ||
            activeQueryRef.current !== buildQuery
          ) {
            pendingRef.current = false;
            return;
          }
          lastPage = page;
          for (const item of page.items) {
            if (!seen.has(item.id)) {
              seen.add(item.id);
              collected.push(item);
            }
          }
          if (!page.nextCursor || page.items.length === 0) break;
          cursor = page.nextCursor;
        }

        if (
          !lastPage ||
          seq !== listSeqRef.current ||
          activeQueryRef.current !== buildQuery
        ) {
          return;
        }

        setMails((previous) => mergeMailOtp(previous, collected));
        setTotalCount(lastPage.totalCount);
        markListFresh(buildQuery, revisionRef.current);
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
        if (
          seq === listSeqRef.current &&
          activeQueryRef.current === buildQuery
        ) {
          const message = parseBackendError(err).message;
          if (mailsRef.current.length > 0) {
            patchScopeState({ loadMoreError: message });
          } else {
            patchScopeState({
              loaded: true,
              isRefreshing: false,
              listError: message,
            });
          }
        }
      } finally {
        inFlightRef.current = false;
        if (
          pendingRef.current &&
          seq === listSeqRef.current &&
          activeQueryRef.current === buildQuery
        ) {
          pendingRef.current = false;
          void run();
        }
      }
    };

    await run();
  }, [
    activeQueryRef,
    buildQuery,
    listSeqRef,
    mailsRef,
    markListFresh,
    patchScopeState,
    refreshCounts,
    revisionRef,
    setMails,
    setTotalCount,
  ]);
}
