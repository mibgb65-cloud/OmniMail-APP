import { useCallback, useEffect, useRef } from "react";
import type { MailSearchQuery } from "../services/backendClient";
import { getListReloadDelayMs } from "./mailListLoadingPolicy";
import { isWailsDesktop } from "./storageHelpers";

interface MailListSyncEffectParams {
  buildQuery: (cursor?: string) => MailSearchQuery;
  searchQuery: string;
  revision: number;
  listActive: boolean;
  reloadMessages: () => Promise<void>;
  refreshCounts: () => Promise<void>;
}

export function useMailListSyncEffect({
  buildQuery,
  searchQuery,
  revision,
  listActive,
  reloadMessages,
  refreshCounts,
}: MailListSyncEffectParams) {
  const lastSearchRef = useRef(searchQuery);
  const loadedScopeRef = useRef<typeof buildQuery | null>(null);
  const loadedRevisionRef = useRef(-1);
  const staleRef = useRef(false);

  const markListStale = useCallback(() => {
    staleRef.current = true;
  }, []);

  const markListFresh = useCallback((scope: typeof buildQuery, rev: number) => {
    loadedScopeRef.current = scope;
    loadedRevisionRef.current = rev;
    staleRef.current = false;
  }, []);

  useEffect(() => {
    const delay = getListReloadDelayMs(lastSearchRef.current, searchQuery);
    lastSearchRef.current = searchQuery;

    if (!listActive) {
      if (
        loadedScopeRef.current !== buildQuery ||
        loadedRevisionRef.current !== revision
      ) {
        staleRef.current = true;
      }
      // 对话视图下暂停普通列表查询，但仍保持侧栏文件夹与标签计数实时刷新
      if (isWailsDesktop()) void refreshCounts();
      return;
    }

    if (
      loadedScopeRef.current === buildQuery &&
      loadedRevisionRef.current === revision &&
      !staleRef.current
    ) {
      return;
    }

    let cancelled = false;
    const run = () => {
      if (cancelled) return;
      staleRef.current = false;
      void reloadMessages();
    };
    if (delay > 0) {
      const timer = window.setTimeout(run, delay);
      return () => {
        cancelled = true;
        window.clearTimeout(timer);
      };
    }
    void Promise.resolve().then(run);
    return () => {
      cancelled = true;
    };
  }, [
    buildQuery,
    listActive,
    refreshCounts,
    reloadMessages,
    revision,
    searchQuery,
  ]);

  return { markListStale, markListFresh };
}
