import {
  useCallback,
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
import { mergeMailOtp } from "./mailOtpMerge";
import { isWailsDesktop } from "./storageHelpers";
import { emptyScopeState, type ScopedPageState } from "./useMailLoadMore";

interface UseMailReloadActionParams {
  buildQuery: (cursor?: string) => MailSearchQuery;
  listSeqRef: MutableRefObject<number>;
  pagingRef: MutableRefObject<object | null>;
  activeQueryRef: MutableRefObject<
    ((cursor?: string) => MailSearchQuery) | null
  >;
  revisionRef: MutableRefObject<number>;
  markFreshRef: MutableRefObject<
    (scope: (cursor?: string) => MailSearchQuery, rev: number) => void
  >;
  mailsRef: MutableRefObject<MailItem[]>;
  onPagingFinishedRef?: MutableRefObject<() => void>;
  setMails: Dispatch<SetStateAction<MailItem[]>>;
  setTotalCount: Dispatch<SetStateAction<number>>;
  setPageState: Dispatch<SetStateAction<ScopedPageState | undefined>>;
  patchScopeState: (patch: Partial<Omit<ScopedPageState, "scope">>) => void;
  refreshCounts: () => Promise<void>;
}

export function useMailReloadAction({
  buildQuery,
  listSeqRef,
  pagingRef,
  activeQueryRef,
  revisionRef,
  markFreshRef,
  mailsRef,
  onPagingFinishedRef,
  setMails,
  setTotalCount,
  setPageState,
  patchScopeState,
  refreshCounts,
}: UseMailReloadActionParams) {
  return useCallback(
    async (retryFromEmpty = false) => {
      if (!isWailsDesktop() || activeQueryRef.current !== buildQuery) return;
      const seq = ++listSeqRef.current;
      const ticket = {};
      pagingRef.current = ticket;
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
        if (seq !== listSeqRef.current) return;
        mailsRef.current = mergeMailOtp(mailsRef.current, page.items);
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
        if (seq !== listSeqRef.current) return;
        patchScopeState({
          loaded: true,
          isRefreshing: false,
          listError: parseBackendError(err).message,
        });
      } finally {
        if (pagingRef.current === ticket) {
          pagingRef.current = null;
          if (seq === listSeqRef.current) onPagingFinishedRef?.current();
        }
      }
    },
    [
      activeQueryRef,
      buildQuery,
      listSeqRef,
      mailsRef,
      markFreshRef,
      onPagingFinishedRef,
      pagingRef,
      patchScopeState,
      refreshCounts,
      revisionRef,
      setMails,
      setPageState,
      setTotalCount,
    ],
  );
}
