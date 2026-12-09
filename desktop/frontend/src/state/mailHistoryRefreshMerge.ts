import type { MailSearchQuery } from "../services/backendClient";
import type { MailItem } from "../types/mail";
import { MAIL_LIST_PAGE_SIZE } from "./mailFilter";
import { mergeMailOtp } from "./mailOtpMerge";

export const MAX_HISTORY_REFRESH_PAGES = 20;

export interface HistoryPageResult {
  items: MailItem[];
  totalCount: number;
  nextCursor: string;
  hasRemoteMore: boolean;
  remoteTotalCount: number;
}

export function appendUniqueMails(
  target: MailItem[],
  seen: Set<string>,
  items: readonly MailItem[],
): void {
  for (const item of items) {
    if (!seen.has(item.id)) {
      seen.add(item.id);
      target.push(item);
    }
  }
}

export function planHistoryRefreshPages(loadedCount: number): {
  targetPages: number;
  exceededCap: boolean;
} {
  const loadedPages = Math.max(1, Math.ceil(loadedCount / MAIL_LIST_PAGE_SIZE));
  return {
    targetPages: Math.min(MAX_HISTORY_REFRESH_PAGES, loadedPages),
    exceededCap: loadedPages > MAX_HISTORY_REFRESH_PAGES,
  };
}

export async function fetchHistoryRefreshWindow<T extends HistoryPageResult>({
  targetPages,
  buildQuery,
  listMessages,
  isValid,
}: {
  targetPages: number;
  buildQuery: (cursor?: string) => MailSearchQuery;
  listMessages: (q: MailSearchQuery) => Promise<T>;
  isValid: () => boolean;
}): Promise<{ collected: MailItem[]; lastPage: T } | null> {
  const collected: MailItem[] = [];
  const seen = new Set<string>();
  let cursor = "";
  let lastPage: T | null = null;

  for (let i = 0; i < targetPages; i++) {
    const page = await listMessages(buildQuery(cursor));
    if (!isValid()) return null;
    lastPage = page;
    appendUniqueMails(collected, seen, page.items);
    if (!page.nextCursor || page.items.length === 0) break;
    cursor = page.nextCursor;
  }

  return lastPage && isValid() ? { collected, lastPage } : null;
}

/**
 * 合并后台历史刷新结果：始终仅采用自首屏起连续核实的键集前缀（最多 MAX_HISTORY_REFRESH_PAGES 页）。
 * 当已加载页数超出上限且第 20 页仍有 nextCursor 时，严禁拼接未经连续性验证的旧断层尾部或沿用旧深尾游标，
 * 而是由调用方采用第 20 页返回的真实 nextCursor，使后续滚动 loadMore 无缝补齐区间内全部新增历史且绝不假报“已显示全部”。
 */
export function mergeHistoryRefreshWindow(
  previous: MailItem[],
  collected: MailItem[],
): MailItem[] {
  return mergeMailOtp(previous, collected);
}
