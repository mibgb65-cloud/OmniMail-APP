import { useI18n } from "../../../i18n";
import type { MailItem } from "../../../types/mail";
import { Badge } from "../../ui/badge";
import {
  authStatusPillClass,
  formatAuthBadgeValue,
} from "./securityBannerPolicy";

export function ReaderAuthBadges({
  warning,
}: {
  warning: MailItem["securityWarning"];
}) {
  const { t } = useI18n();
  const authBadges = warning
    ? [
        { name: "SPF", value: warning.spf },
        { name: "DKIM", value: warning.dkim },
        { name: "DMARC", value: warning.dmarc },
      ]
    : [];

  return (
    <div
      className="phishing-auth-pills"
      aria-label={t("security.authPillsAria")}
    >
      {authBadges.map(({ name, value }) => (
        <Badge
          variant="base"
          key={name}
          className={`phishing-auth-pill ${authStatusPillClass(value)}`}
        >
          {name}: {formatAuthBadgeValue(value)}
        </Badge>
      ))}
    </div>
  );
}
