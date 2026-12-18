import * as service from "../../bindings/omnimail/services/contactservice";
import type { EmailAccount } from "../types/account";

export type BackupVersion = NonNullable<
  Awaited<ReturnType<typeof service.ListContactBackups>>
>[number];
export const contactBackup = {
  save: service.BackupContacts,
  list: service.ListContactBackups,
  restore: service.RestoreContacts,
};

export function canBackUp(account: EmailAccount) {
  return (
    account.protocol === "imap" &&
    !!account.imap?.host &&
    account.imap.port > 0 &&
    !["workbuddy", "muse", "local-archive", "jmap"].includes(account.provider)
  );
}
