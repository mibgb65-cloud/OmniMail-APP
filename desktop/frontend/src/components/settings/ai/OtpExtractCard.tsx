import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { otpApi } from "../../../services/otpApi";
import { useApp } from "../../../state/AppContext";
import type { OtpSettings } from "../../../types/settings";
import { SwitchRow } from "../SwitchRow";
import { OtpCloudFields } from "./OtpCloudFields";

export function OtpExtractCard() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const settings = workspace.settings;
  const [busy, setBusy] = useState(false);
  const [consent, setConsent] = useState<Partial<OtpSettings>>();
  const [feedback, setFeedback] = useState<{ text: string; error?: boolean }>();
  const cloud = settings.otpEngine === "clairic";

  const run = async (
    action: () => Promise<string>,
    errorText = t("otp.saveFail"),
  ) => {
    setBusy(true);
    setFeedback(undefined);
    try {
      setFeedback({ text: await action() });
      return true;
    } catch (err) {
      setFeedback({
        text:
          parseBackendError(err).code === "ERR_OTP_NOT_CONFIGURED"
            ? t("otp.notConfigured")
            : errorText,
        error: true,
      });
      return false;
    } finally {
      setBusy(false);
    }
  };
  const save = (patch: Partial<OtpSettings> & { apiToken?: string }) =>
    run(async () => {
      workspace.applySettingsFromBackend(await otpApi.save(patch));
      return t("otp.saved");
    });

  return (
    <section
      className="settings-card otp-settings"
      aria-labelledby="otp-settings-title"
      id="otp-settings"
    >
      <div className="otp-card-head">
        <strong id="otp-settings-title" style={{ fontSize: 14 }}>
          {t("otp.title")}
        </strong>
        {cloud && !settings.otpCloudflareEndpoint && (
          <span className="pill pill-accent">{t("otp.zeroRetention")}</span>
        )}
      </div>
      <SwitchRow
        heading={t("otp.enable")}
        desc={t("otp.privacy")}
        checked={settings.otpExtractEnabled}
        disabled={busy || !!consent}
        onChange={(value) =>
          value
            ? setConsent({ otpExtractEnabled: true })
            : void save({ otpExtractEnabled: false })
        }
      />
      <div className="otp-engine-block">
        <div
          className="otp-engine-segment"
          role="group"
          aria-label={t("otp.title")}
        >
          {(["clairic", "local"] as const).map((engine) => (
            <button
              key={engine}
              type="button"
              className={`otp-seg-btn${settings.otpEngine === engine ? " is-active" : ""}`}
              aria-pressed={settings.otpEngine === engine}
              disabled={busy || !!consent}
              onClick={() => {
                if (settings.otpEngine === engine) return;
                const patch = { otpEngine: engine };
                if (engine === "clairic" && settings.otpExtractEnabled)
                  setConsent(patch);
                else void save(patch);
              }}
            >
              {t(engine === "clairic" ? "otp.cloud" : "otp.local")}
            </button>
          ))}
        </div>
        <p
          className="text-xs text-muted otp-engine-note"
          role={consent ? "status" : undefined}
        >
          {t(
            (consent?.otpEngine ? consent.otpEngine === "clairic" : cloud)
              ? "otp.cloudNotice"
              : "otp.localNotice",
          )}
        </p>
        {consent && (
          <div className="otp-actions">
            <button
              type="button"
              disabled={busy}
              className="btn btn-primary btn-sm"
              onClick={() =>
                void save(consent).then((ok) => ok && setConsent(undefined))
              }
            >
              {t("otp.confirm")}
            </button>
            <button
              type="button"
              disabled={busy}
              className="btn btn-secondary btn-sm"
              onClick={() => setConsent(undefined)}
            >
              {t("otp.cancel")}
            </button>
          </div>
        )}
      </div>
      {cloud && (
        <OtpCloudFields
          settings={settings}
          busy={busy || !!consent}
          onConfig={(act, account, endpoint, token) => {
            const patch = {
              otpCloudflareAccountId: account,
              otpCloudflareEndpoint: endpoint,
              apiToken: token,
            };
            if (act === "save") return save(patch);
            return run(async () => {
              const result = await otpApi.test(patch);
              if (!result.ok) throw new Error();
              return t("otp.testOK", {
                code: result.code,
                confidence: (result.confidence * 100).toFixed(1),
                passes: result.passes,
                ms: result.latencyMs,
              });
            }, t("otp.testFail"));
          }}
          onClear={() =>
            run(async () => {
              workspace.applySettingsFromBackend(await otpApi.clear());
              return t("otp.saved");
            })
          }
        />
      )}
      <SwitchRow
        heading={t("otp.showInToast")}
        desc={t("otp.toastHint")}
        checked={settings.otpShowCodeInSystemToast}
        disabled={busy || !!consent}
        onChange={(value) => void save({ otpShowCodeInSystemToast: value })}
      />
      <SwitchRow
        heading={t("otp.autoCopy")}
        desc={t("otp.clipboardHint")}
        checked={settings.otpAutoCopyToClipboard}
        disabled={busy || !!consent}
        onChange={(value) => void save({ otpAutoCopyToClipboard: value })}
      />
      <SwitchRow
        heading={t("otp.markRead")}
        checked={settings.otpMarkReadOnCopy}
        disabled={busy || !!consent}
        onChange={(value) => void save({ otpMarkReadOnCopy: value })}
      />
      {feedback && (
        <p
          className={`ai-provider-feedback${feedback.error ? " error" : ""}`}
          role={feedback.error ? "alert" : "status"}
        >
          {feedback.text}
        </p>
      )}
    </section>
  );
}
