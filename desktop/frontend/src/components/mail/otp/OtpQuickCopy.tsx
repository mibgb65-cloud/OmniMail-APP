import { Button } from "../../ui/button";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { otpApi } from "../../../services/otpApi";
import type { NotificationMailIntent } from "../../../state/notificationMailIntent";
import type { MailOtp } from "../../../types/mail";

export function formatOtpCode(code: string) {
  return /^\d{6}$/.test(code) ? `${code.slice(0, 3)} ${code.slice(3)}` : code;
}

export function OtpQuickCopy({
  otp,
  target,
  variant,
  markRead,
}: {
  otp: MailOtp;
  target: NotificationMailIntent;
  variant: "list" | "reader" | "floating";
  markRead: boolean;
}) {
  const { t } = useI18n();
  const [now, setNow] = useState(Date.now);
  const [status, setStatus] = useState<
    "copied" | "copiedRead" | "copyFailed"
  >();
  const [copying, setCopying] = useState(false);
  const timeout = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const seconds = Math.max(0, Math.ceil((otp.expiresAtUnixMs - now) / 1000));
  const expired = seconds === 0;

  useEffect(() => {
    if (expired) return;
    const timer = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(timer);
  }, [expired]);
  useEffect(() => () => clearTimeout(timeout.current), []);

  const copy = async () => {
    setCopying(true);
    clearTimeout(timeout.current);
    try {
      const res = await otpApi.copy(target);
      setStatus(res.markedRead ? "copiedRead" : "copied");
    } catch {
      setStatus("copyFailed");
    } finally {
      setCopying(false);
      timeout.current = setTimeout(() => setStatus(undefined), 2000);
    }
  };
  const time = `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, "0")}`;

  return (
    <div className={`otp-quick-copy otp-${variant}`} data-expired={expired}>
      <div className="otp-code-row">
        {variant !== "floating" && (
          <span className="text-xs">{t("otp.code")}</span>
        )}
        <code>{variant === "list" ? otp.code : formatOtpCode(otp.code)}</code>
        <span
          className="otp-expiry"
          title={otp.expiresMinutes ? undefined : t("otp.defaultWindow")}
        >
          {expired ? t("otp.expired") : t("otp.expiresIn", { time })}
        </span>
      </div>
      {!expired && (
        <Button
          variant="base"
          className={`btn-sm otp-copy-button${variant !== "list" ? " btn-primary" : ""}`}
          disabled={copying}
          onClick={(event) => {
            event.stopPropagation();
            void copy();
          }}
        >
          {t(
            variant === "list"
              ? "otp.copy"
              : markRead
                ? "otp.copyAndRead"
                : "otp.copyOnly",
          )}
        </Button>
      )}
      {status && (
        <span
          role="status"
          className={
            status === "copyFailed" ? "otp-copy-error" : "otp-copy-success"
          }
        >
          {t(`otp.${status}`)}
        </span>
      )}
    </div>
  );
}
