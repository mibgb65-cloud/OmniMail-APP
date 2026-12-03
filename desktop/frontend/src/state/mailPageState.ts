import type { MailSearchQuery } from "../services/backendClient";

export interface ScopedPageState {
  scope: (cursor?: string) => MailSearchQuery;
  loaded: boolean;
  isRefreshing: boolean;
  listError: string;
  nextCursor: string;
  hasRemoteMore: boolean;
  remoteTotalCount: number;
  loadingMore: boolean;
  loadingRemoteOlder: boolean;
  loadMoreError: string;
}

export function emptyScopeState(
  scope: (cursor?: string) => MailSearchQuery,
): ScopedPageState {
  return {
    scope,
    loaded: false,
    isRefreshing: false,
    listError: "",
    nextCursor: "",
    hasRemoteMore: false,
    remoteTotalCount: 0,
    loadingMore: false,
    loadingRemoteOlder: false,
    loadMoreError: "",
  };
}
