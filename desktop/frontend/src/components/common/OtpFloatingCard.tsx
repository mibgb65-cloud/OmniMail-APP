import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useEffect, useRef, useState } from "react";
import { Events } from "@wailsio/runtime";
import { useI18n } from "../../i18n";
import { parseMailOtpEvent, type MailOtpDetected } from "../../services/otpApi";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import { OtpQuickCopy } from "../mail/otp/OtpQuickCopy";
import { Icon } from "./Icon";

export function OtpFloatingOverlay() {
  const { workspace, mailStore, desktopBridge } = useApp();
  const { activeProfileId, activeProfile, settings, overlay } = workspace;
  const locked =
    activeProfile?.locked ||
    (overlay.type === "profile-manage" && overlay.mode === "unlock");
  if (!settings.otpExtractEnabled || locked || !isWailsDesktop()) return null;
  return (
    <OtpEventCard
      key={activeProfileId}
      profileId={activeProfileId}
      markRead={settings.otpMarkReadOnCopy}
      onDetected={(event) =>
        mailStore.notificationActions.updateOtp(event.mailId, event.otp)
      }
      onOpen={desktopBridge.onOpenNotification}
    />
  );
}

function OtpEventCard({
  profileId,
  markRead,
  onDetected,
  onOpen,
}: {
  profileId: string;
  markRead: boolean;
  onDetected: (event: MailOtpDetected) => void;
  onOpen: (
    target: Pick<MailOtpDetected, "profileId" | "mailId" | "accountId">,
  ) => void;
}) {
  const [latest, setLatest] = useState<MailOtpDetected>();
  const callbacks = useRef(onDetected);
  useEffect(() => {
    callbacks.current = onDetected;
  }, [onDetected]);
  useEffect(
    () =>
      Events.On("omnimail:mail:otp-detected", ({ data }) => {
        const event = parseMailOtpEvent(data);
        if (!event || event.profileId !== profileId) return;
        callbacks.current(event);
        if (event.otp.expiresAtUnixMs > Date.now()) setLatest(event);
      }),
    [profileId],
  );
  if (!latest) return null;
  return (
    <OtpFloatingCard
      key={`${latest.mailId}:${latest.otp.extractedAtMs}`}
      event={latest}
      markRead={markRead}
      onDismiss={() => setLatest(undefined)}
      onOpen={() =>
        onOpen({
          profileId,
          mailId: latest.mailId,
          accountId: latest.accountId,
        })
      }
    />
  );
}

export function OtpFloatingCard({
  event,
  markRead,
  onDismiss,
  onOpen,
}: {
  event: MailOtpDetected;
  markRead: boolean;
  onDismiss: () => void;
  onOpen: () => void;
}) {
  const { t } = useI18n();
  const [hover, setHover] = useState(false);
  const [focused, setFocused] = useState(false);
  const [closing, setClosing] = useState(false);
  const remain = useRef(12_000);
  const dismiss = useRef(onDismiss);
  useEffect(() => {
    dismiss.current = onDismiss;
  }, [onDismiss]);
  useEffect(() => {
    if (closing) {
      const id = window.setTimeout(() => dismiss.current(), 220);
      return () => window.clearTimeout(id);
    }
    const close = () => setClosing(true);
    const escape = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !e.defaultPrevented) close();
    };
    document.addEventListener("keydown", escape);
    const start = Date.now();
    const timer =
      hover || focused ? undefined : window.setTimeout(close, remain.current);
    return () => {
      document.removeEventListener("keydown", escape);
      if (timer !== undefined) {
        window.clearTimeout(timer);
        remain.current = Math.max(0, remain.current - (Date.now() - start));
      }
    };
  }, [closing, hover, focused]);
  const { otp } = event;
  return (
    <section
      className="otp-floating-card"
      data-closing={closing}
      aria-label={t("otp.code")}
      inert={closing}
      onMouseEnter={() => setHover(true)}
      onMouseLeave={() => setHover(false)}
      onFocus={() => setFocused(true)}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget)) setFocused(false);
      }}
    >
      <div className="otp-floating-header">
        <Badge variant="accent" className="truncate">
          {otp.issuer || t("otp.code")}
        </Badge>
        <span className="text-xs text-muted">
          {otp.source === "clairic"
            ? t("otp.confidence", {
                confidence: (otp.confidence * 100).toFixed(1),
              })
            : t("otp.localSource")}
        </span>
        <Button
          variant="icon"
          aria-label={t("otp.dismiss")}
          onClick={() => setClosing(true)}
        >
          <Icon name="x" size={14} />
        </Button>
      </div>
      <OtpQuickCopy
        otp={otp}
        target={{
          profileId: event.profileId,
          mailId: event.mailId,
          accountId: event.accountId,
        }}
        markRead={markRead}
        variant="floating"
      />
      <div className="otp-actions">
        <Button
          variant="base"
          size="sm"
          onClick={() => {
            onOpen();
            setClosing(true);
          }}
        >
          {t("otp.original")}
        </Button>
        {event.autoCopied && (
          <span className="text-xs otp-copy-success">
            {t("otp.autoCopied")}
          </span>
        )}
      </div>
    </section>
  );
}
