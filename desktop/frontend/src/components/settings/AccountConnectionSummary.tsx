import { Badge } from "../ui/badge";
import { useI18n } from "../../i18n";
import { isLocalArchiveAccount, type EmailAccount } from "../../types/account";

export function AccountStatusPill({ account }: { account: EmailAccount }) {
  const { t } = useI18n();
  if (isLocalArchiveAccount(account)) {
    return <Badge>{t("mailImport.localArchiveBadge")}</Badge>;
  }
  const meta =
    account.status === "connected"
      ? { tone: "pill-success", text: t("settings.statusHealthy") }
      : account.status === "auth-expired"
        ? { tone: "pill-danger", text: t("settings.statusExpired") }
        : account.status === "error"
          ? {
              tone: "pill-danger",
              text: t(
                account.lastError?.includes("[ERR_PROXY_UNREACHABLE]")
                  ? "networkProxy.accountPaused"
                  : "sidebar.statusError",
              ),
            }
          : { tone: "pill-warning", text: t("settings.statusSyncing") };
  return (
    <Badge variant="base" className={meta.tone}>
      {meta.text}
    </Badge>
  );
}

export function AccountConnectionSummary({
  account,
}: {
  account: EmailAccount;
}) {
  const { t } = useI18n();
  if (isLocalArchiveAccount(account)) {
    return (
      <div className="text-xs text-muted">
        {`${account.email} · ${t("mailImport.localArchiveConnSummary")}`}
      </div>
    );
  }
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
          <Badge variant="success">{t("networkProxy.gmailLane")}</Badge>{" "}
          <span className="text-muted">
            {t("networkProxy.gmailDescription")}
          </span>
        </div>
      )}
    </>
  );
}
