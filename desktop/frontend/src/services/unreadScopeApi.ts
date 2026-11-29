import * as MailService from "../../bindings/omnimail/services/mailservice";
import { INITIAL_MAILS } from "../data/mails";
import { isWailsDesktop } from "../state/storageHelpers";
import { matchesUnreadScope } from "../state/unreadScope";
import type { MarkAllReadScope, MarkAllReadResult } from "../types/mail";
export const unreadScopeApi = {
  async countUnreadInScope(s: MarkAllReadScope, mails = INITIAL_MAILS) {
    return isWailsDesktop()
      ? MailService.CountUnreadInScope(s)
      : mails.filter((m) => matchesUnreadScope(m, s)).length;
  },
  async markAllRead(
    s: MarkAllReadScope,
    mails = INITIAL_MAILS,
  ): Promise<MarkAllReadResult> {
    if (isWailsDesktop()) {
      const r = await MailService.MarkAllRead(s);
      return { updatedCount: r.updatedCount, mailIds: r.mailIds ?? [] };
    }
    const mailIds = mails
      .filter((m) => matchesUnreadScope(m, s))
      .map((m) => m.id);
    return { mailIds, updatedCount: mailIds.length };
  },
};
