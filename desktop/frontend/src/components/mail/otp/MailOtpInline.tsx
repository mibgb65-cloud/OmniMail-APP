import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { OtpQuickCopy } from "./OtpQuickCopy";

export function MailOtpInline({
  mail,
  variant,
}: {
  mail: MailItem;
  variant: "list" | "reader";
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  if (
    !mail.otp ||
    !workspace.settings.otpExtractEnabled ||
    workspace.activeProfile?.locked ||
    mail.folder === "spam" ||
    mail.folder === "trash"
  )
    return null;
  return (
    <div className={variant === "reader" ? "otp-reader-banner" : undefined}>
      {variant === "reader" && (
        <span className="text-xs text-muted">
          {t(
            mail.otp.source === "clairic"
              ? "otp.clairicSource"
              : "otp.localSource",
          )}
        </span>
      )}
      <OtpQuickCopy
        key={`${mail.id}:${mail.otp.extractedAtMs}`}
        otp={mail.otp}
        target={{
          profileId: workspace.activeProfileId,
          mailId: mail.id,
          accountId: mail.accountId,
        }}
        variant={variant}
        markRead={workspace.settings.otpMarkReadOnCopy}
      />
    </div>
  );
}
