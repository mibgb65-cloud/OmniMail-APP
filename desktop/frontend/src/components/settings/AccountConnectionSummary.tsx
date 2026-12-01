import { useI18n } from "../../i18n";
import type { EmailAccount } from "../../types/account";

export function AccountConnectionSummary({
  account,
}: {
  account: EmailAccount;
}) {
  const { t } = useI18n();
  const receive =
    account.protocol === "jmap"
      ? "JMAP"
      : `IMAP: ${account.imap.host}:${account.imap.port}`;
  const gmail = account.sendMode === "gmail_api";
  const send =
    account.protocol !== "jmap" && !gmail
      ? ` · SMTP: ${account.smtp.host}:${account.smtp.port}`
      : "";
  return (
    <>
      <div className="text-xs text-muted">{`${account.email} · ${receive}${send}`}</div>
      {gmail && (
        <div className="text-xs">
          <span className="pill pill-success">
            {t("networkProxy.gmailLane")}
          </span>{" "}
          <span className="text-muted">
            {t("networkProxy.gmailDescription")}
          </span>
        </div>
      )}
    </>
  );
}
