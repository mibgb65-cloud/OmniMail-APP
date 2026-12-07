import { INITIAL_MAILS } from "../src/data/mails";
import type { mailApi } from "../src/services/backendClient";
import type { MailItem } from "../src/types/mail";

export type MailListPage = Awaited<ReturnType<typeof mailApi.listMessages>>;

export function makeHistoryMail(index: number, idOverride?: string): MailItem {
  return {
    ...INITIAL_MAILS[0],
    id: idOverride ?? `mail-${index}`,
    accountId: "acc-qq",
    folder: "inbox",
    subject: `Mail ${index}`,
    receivedAtUnixMs: 1_700_000_000_000 - index * 1000,
    unread: false,
  };
}

export function makeHistoryRange(start: number, count: number): MailItem[] {
  return Array.from({ length: count }, (_, i) => makeHistoryMail(start + i));
}

export function makeHistoryPage(
  items: MailItem[],
  totalCount: number,
  nextCursor: string,
  hasRemoteMore: boolean,
  remoteTotalCount: number,
): MailListPage {
  return { items, totalCount, nextCursor, hasRemoteMore, remoteTotalCount };
}

export interface Deferred<T> {
  promise: Promise<T>;
  resolve: (value: T) => void;
}

export function createDeferred<T>(): Deferred<T> {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((r) => {
    resolve = r;
  });
  return { promise, resolve };
}

/** 模拟后端按 (receivedAtUnixMs DESC, id DESC) 的真实键集分页游标切页。 */
export function sliceKeysetPage(
  allSorted: readonly MailItem[],
  cursor: string | undefined,
  limit = 50,
): MailListPage {
  let startIdx = 0;
  if (cursor) {
    const sep = cursor.indexOf(":");
    const curTs = Number(cursor.slice(0, sep));
    const curId = cursor.slice(sep + 1);
    startIdx = allSorted.findIndex(
      (m) =>
        m.receivedAtUnixMs < curTs ||
        (m.receivedAtUnixMs === curTs && m.id < curId),
    );
    if (startIdx < 0) startIdx = allSorted.length;
  }
  const items = allSorted.slice(startIdx, startIdx + limit);
  const hasMore = startIdx + limit < allSorted.length;
  const tail = items[items.length - 1];
  const nextCursor =
    hasMore && tail ? `${tail.receivedAtUnixMs}:${tail.id}` : "";
  return makeHistoryPage(
    items,
    allSorted.length,
    nextCursor,
    false,
    allSorted.length,
  );
}
