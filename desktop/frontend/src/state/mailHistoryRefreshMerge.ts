import type { MailItem } from "../types/mail";
import { MAIL_LIST_PAGE_SIZE } from "./mailFilter";
import { mergeMailOtp } from "./mailOtpMerge";

export const MAX_HISTORY_REFRESH_PAGES = 20;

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

function isOlderThanBoundary(item: MailItem, boundary: MailItem): boolean {
  const itemTs = item.receivedAtUnixMs;
  const boundTs = boundary.receivedAtUnixMs;
  if (itemTs && boundTs) {
    if (itemTs !== boundTs) return itemTs < boundTs;
    return item.id < boundary.id;
  }
  return false;
}

/**
 * 合并后台历史刷新结果；当已加载页数超出 MAX_HISTORY_REFRESH_PAGES 且第 20 页后仍有更早数据时，
 * 保留拼接早于第 20 页末尾游标的原有尾部条目，防止深滚长列表被截断。
 */
export function mergeHistoryRefreshWindow(
  previous: MailItem[],
  collected: MailItem[],
  preserveTail: boolean,
): {
  items: MailItem[];
  preservedTail: boolean;
} {
  if (!preserveTail || collected.length === 0 || previous.length === 0) {
    return {
      items: mergeMailOtp(previous, collected),
      preservedTail: false,
    };
  }

  const seen = new Set(collected.map((item) => item.id));
  const boundary = collected[collected.length - 1];
  const hasBoundaryTs = Boolean(boundary.receivedAtUnixMs);
  let lastMatchedIdx = -1;
  if (!hasBoundaryTs) {
    for (let i = previous.length - 1; i >= 0; i--) {
      if (seen.has(previous[i].id)) {
        lastMatchedIdx = i;
        break;
      }
    }
  }

  const tail: MailItem[] = [];
  for (let i = 0; i < previous.length; i++) {
    const item = previous[i];
    if (seen.has(item.id)) continue;
    const isTailItem =
      hasBoundaryTs && item.receivedAtUnixMs
        ? isOlderThanBoundary(item, boundary)
        : i > lastMatchedIdx;
    if (isTailItem) {
      tail.push(item);
    }
  }

  if (tail.length === 0) {
    return {
      items: mergeMailOtp(previous, collected),
      preservedTail: false,
    };
  }

  return {
    items: mergeMailOtp(previous, [...collected, ...tail]),
    preservedTail: true,
  };
}
