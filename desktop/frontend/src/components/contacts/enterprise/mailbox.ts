import type { EmailAccount } from "../../../types/account";

export function supportsDirectory(account: EmailAccount) {
  const host = account.imap?.host?.trim().toLowerCase().replace(/\.+$/, "");
  return (
    (account.provider === "mail263" || account.provider === "imap") &&
    (!account.protocol || account.protocol === "imap") &&
    ["app-password", "authcode", "basic", "imap", "password"].includes(
      account.authMode,
    ) &&
    (host === "imap.263.net" || host === "imap.263xmail.com")
  );
}
