import { Badge } from "../../ui/badge";
import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { otpApi } from "../../../services/otpApi";
import { useApp } from "../../../state/AppContext";
import type { OtpSettings } from "../../../types/settings";
import { SettingsSection } from "../SettingsGroup";
import { SwitchRow } from "../SwitchRow";
import { OtpCloudFields } from "./OtpCloudFields";

export function OtpExtractCard() {
  const { workspace } = useApp();
  const { t } = useI18n();
  const { settings, activeProfileId: profileId } = workspace;
  const [busy, setBusy] = useState(false);
  const [consent, setConsent] = useState<Partial<OtpSettings>>();
  const [feedback, setFeedback] = useState<{ text: string; error?: boolean }>();
  const cloud = settings.otpEngine === "clairic";
  const selection = consent?.otpEngine ?? settings.otpEngine;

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
      workspace.applySettingsFromBackend(await otpApi.save(patch), profileId);
      return t("otp.saved");
    });

  return (
    <div className="settings-stack" id="otp-settings">
      <SettingsSection title={t("settings.otpEngineHeading")}>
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
          <div className="settings-item-title">
            <div
              className="settings-choice"
              role="group"
              aria-label={t("otp.title")}
            >
              {(["clairic", "local"] as const).map((engine) => (
                <Button
                  variant="plain"
                  key={engine}
                  className="settings-choice-item"
                  aria-pressed={selection === engine}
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
                </Button>
              ))}
            </div>
            {cloud && settings.otpExtractEnabled && (
              <Badge variant="accent">
                {t(
                  !settings.otpCloudflareTokenMasked
                    ? "otp.cloudPending"
                    : settings.otpCloudflareEndpoint
                      ? "otp.gatewayMode"
                      : "otp.zeroRetention",
                )}
              </Badge>
            )}
          </div>
          <p
            className="text-xs text-muted otp-engine-note"
            role={consent ? "status" : undefined}
          >
            {t(selection === "clairic" ? "otp.cloudNotice" : "otp.localNotice")}
          </p>
          {consent && (
            <div className="settings-actions">
              <Button
                size="sm"
                disabled={busy}
                onClick={() =>
                  void save(consent).then((ok) => ok && setConsent(undefined))
                }
              >
                {t("otp.confirm")}
              </Button>
              <Button
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={() => setConsent(undefined)}
              >
                {t("otp.cancel")}
              </Button>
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
                workspace.applySettingsFromBackend(
                  await otpApi.clear(),
                  profileId,
                );
                return t("otp.saved");
              })
            }
          />
        )}
      </SettingsSection>
      <SettingsSection title={t("settings.otpActionHeading")}>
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
      </SettingsSection>
      {feedback && (
        <p
          className={`ai-provider-feedback${feedback.error ? " error" : ""}`}
          role={feedback.error ? "alert" : "status"}
        >
          {feedback.text}
        </p>
      )}
    </div>
  );
}
