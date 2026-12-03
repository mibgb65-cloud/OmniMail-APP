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
