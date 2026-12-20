import { Badge } from "../ui/badge";
import { useI18n } from "../../i18n";
import type { OAuthUiStage } from "./useOAuthFlowSession";

export function OAuthStepRows({
  stage,
  isProbeOrVault,
  isConfigErr,
}: {
  stage: OAuthUiStage;
  isProbeOrVault: boolean;
  isConfigErr: boolean;
}) {
  const { t } = useI18n();
  const waiting = stage === "waiting";
  const verifying = stage === "verifying";

  const step1Tone =
    isProbeOrVault || verifying
      ? "pill-success"
      : isConfigErr
        ? "pill-neutral"
        : "pill-accent";
  const step1Text =
    isProbeOrVault || verifying
      ? t("onboarding.oauthStatusReadyCheck")
      : isConfigErr
        ? t("onboarding.oauthStatusPending")
        : t("onboarding.oauthStatusReady");

  const step2Tone = isProbeOrVault
    ? "pill-success"
    : verifying
      ? "pill-accent"
      : waiting
        ? "pill-neutral"
        : "pill-warning";
  const step2Text = isProbeOrVault
    ? t("onboarding.oauthStatusGrantedCheck")
    : verifying
      ? t("onboarding.oauthStatusGranted")
      : waiting
        ? t("onboarding.oauthStatusPending")
        : isConfigErr
          ? t("onboarding.oauthWaitingManual")
          : t("onboarding.oauthStatusRetryConsent");

  const step3Tone = isProbeOrVault
    ? "pill-danger"
    : verifying
      ? "pill-accent"
      : "pill-neutral";
  const step3Text = isProbeOrVault
    ? t("onboarding.oauthStatusProbeFailed")
    : verifying
      ? t("onboarding.oauthStatusVerifying")
      : t("onboarding.localEncryptedPill");

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
      <div className="pcm-oauth-row">
        <span>{t("onboarding.oauthStepBrowserLabel")}</span>
        <Badge variant="base" className={step1Tone}>
          {step1Text}
        </Badge>
      </div>
      <div className="pcm-oauth-row">
        <span>{t("onboarding.oauthStepConsentLabel")}</span>
        <Badge variant="base" className={step2Tone}>
          {step2Text}
        </Badge>
      </div>
      <div className="pcm-oauth-row">
        <span>{t("onboarding.oauthStepCallbackLabel")}</span>
        <Badge variant="base" className={step3Tone}>
          {step3Text}
        </Badge>
      </div>
    </div>
  );
}
