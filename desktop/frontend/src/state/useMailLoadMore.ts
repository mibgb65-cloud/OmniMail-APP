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
import { MAIL_LIST_PAGE_SIZE } from "./mailFilter";
import {
  buildTailMailCursor,
  canBackfillRemoteFolder,
  mergeOlderMailItems,
  type RemoteBackfillEligibility,
} from "./mailListBackfillPolicy";
import { emptyScopeState, type ScopedPageState } from "./mailPageState";
import { isWailsDesktop } from "./storageHelpers";

export { emptyScopeState, type ScopedPageState };

interface UseMailLoadMoreParams {
  buildQuery: (cursor?: string) => MailSearchQuery;
  accountId: string | null;
  backfillCtx: RemoteBackfillEligibility;
  nextCursor: string;
  hasRemoteMore: boolean;
  loadMoreError: string;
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
  onRetryLocalRefresh?: () => Promise<void>;
  onPagingFinished?: () => void;
}

export function useMailLoadMore({
  buildQuery,
  accountId,
  backfillCtx,
  nextCursor,
  hasRemoteMore,
  loadMoreError,
  listSeqRef,
  pagingRef,
  activeQueryRef,
  mailsRef,
  setMails,
  setTotalCount,
  patchScopeState,
  refreshCounts,
  onRetryLocalRefresh,
  onPagingFinished,
}: UseMailLoadMoreParams) {
  return useCallback(
    async (manual = false) => {
      if (
        !isWailsDesktop() ||
        activeQueryRef.current !== buildQuery ||
        pagingRef.current
      ) {
        return;
      }
      if (!manual && loadMoreError) return;

      const seq = listSeqRef.current;
      const ticket = {};

      if (nextCursor) {
        pagingRef.current = ticket;
        patchScopeState({ loadingMore: true, loadMoreError: "" });
        try {
          const page = await mailApi.listMessages(buildQuery(nextCursor));
          if (seq !== listSeqRef.current) return;
          mailsRef.current = mergeOlderMailItems(mailsRef.current, page.items);
          setMails((prev) => mergeOlderMailItems(prev, page.items));
          setTotalCount(page.totalCount);
          patchScopeState({
            nextCursor: page.nextCursor,
            hasRemoteMore: page.hasRemoteMore,
            remoteTotalCount: page.remoteTotalCount,
            loadingMore: false,
          });
        } catch (err) {
          if (seq === listSeqRef.current) {
            patchScopeState({
              loadingMore: false,
              loadMoreError: parseBackendError(err).message,
            });
          }
        } finally {
          if (pagingRef.current === ticket) {
            pagingRef.current = null;
            if (seq === listSeqRef.current) onPagingFinished?.();
          }
        }
        return;
      }

      // 整批邮件收进已有行时，触底标记可能一直可见，后续交给“加载更早邮件”。
      if (!manual && mailsRef.current.some((mail) => mail.senderGroup)) return;
      if (!hasRemoteMore || !canBackfillRemoteFolder(backfillCtx, manual)) {
        if (manual && loadMoreError && onRetryLocalRefresh) {
          await onRetryLocalRefresh();
        }
        return;
      }
      pagingRef.current = ticket;
      patchScopeState({ loadingRemoteOlder: true, loadMoreError: "" });
      try {
        const res = await mailApi.loadOlderMessages(
          accountId ?? "",
          backfillCtx.activeFolder,
          MAIL_LIST_PAGE_SIZE,
        );
        if (seq !== listSeqRef.current) return;
        // 历史邮件可能归入已有联系人，刷新当前列表以重算分组和游标。
        if (buildQuery().groupBySender && onRetryLocalRefresh) {
          patchScopeState({ loadingRemoteOlder: false });
          await onRetryLocalRefresh();
          return;
        }
        const tailCursor = buildTailMailCursor(mailsRef.current);
        const [page] = await Promise.all([
          mailApi.listMessages(buildQuery(tailCursor)),
          refreshCounts(),
        ]);
        if (seq !== listSeqRef.current) return;
        if (page.items.length > 0) {
          mailsRef.current = mergeOlderMailItems(mailsRef.current, page.items);
          setMails((prev) => mergeOlderMailItems(prev, page.items));
        }
        setTotalCount(page.totalCount);
        patchScopeState({
          nextCursor: page.nextCursor,
          hasRemoteMore: page.hasRemoteMore,
          remoteTotalCount: page.remoteTotalCount || res.remoteTotal,
          loadingRemoteOlder: false,
          loadMoreError: "",
        });
      } catch (err) {
        if (seq === listSeqRef.current) {
          patchScopeState({
            loadingRemoteOlder: false,
            loadMoreError: parseBackendError(err).message,
          });
        }
      } finally {
        if (pagingRef.current === ticket) {
          pagingRef.current = null;
          if (seq === listSeqRef.current) onPagingFinished?.();
        }
      }
    },
    [
      accountId,
      activeQueryRef,
      backfillCtx,
      buildQuery,
      hasRemoteMore,
      listSeqRef,
      loadMoreError,
      mailsRef,
      nextCursor,
      onPagingFinished,
      onRetryLocalRefresh,
      pagingRef,
      patchScopeState,
      refreshCounts,
      setMails,
      setTotalCount,
    ],
  );
}
