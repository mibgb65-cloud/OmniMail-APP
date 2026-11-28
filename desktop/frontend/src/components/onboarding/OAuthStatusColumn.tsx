import { useI18n } from "../../i18n";
import type { ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { ProviderConnectInfoBanner } from "./ProviderConnectShell";
import type { OAuthUiStage } from "./useOAuthFlowSession";

export function OAuthStatusColumn({
  provider,
  stage,
  verifyingEmail,
  authUrl,
  errorMsg,
  onCopyLink,
  onSwitchAppPassword,
  onOpenOAuthSettings,
}: {
  provider: ProviderId;
  stage: OAuthUiStage;
  verifyingEmail?: string;
  authUrl: string;
  errorMsg: string;
  onCopyLink: () => void;
  onSwitchAppPassword: () => void;
  onOpenOAuthSettings: () => void;
}) {
  const { t } = useI18n();
  const waiting = stage === "waiting";
  const verifying = stage === "verifying";
  const isOutlook = provider === "outlook";

  const listeningLabel = isOutlook
    ? t("onboarding.oauthCallbackListeningLocalhost")
    : t("onboarding.oauthCallbackListening");
  const defaultHint = isOutlook
    ? t("onboarding.oauthOutlookDefaultHint")
    : t("onboarding.oauthDefaultHint");
  const fallbackBannerDesc = isOutlook
    ? t("onboarding.oauthOutlookFallbackHint")
    : t("onboarding.oauthFallbackHint");

  const titleText = verifying
    ? t("onboarding.oauthVerifyingTitle")
    : waiting
      ? t("onboarding.oauthWaitingTitle")
      : t("onboarding.oauthFailedTitle");
  const badgeText = verifying
    ? t("onboarding.oauthVerifyingPill")
    : waiting
      ? listeningLabel
      : t("onboarding.oauthWaitingManual");
  const bodyHint = verifying
    ? verifyingEmail
      ? t("onboarding.oauthVerifyingHint", { email: verifyingEmail })
      : t("onboarding.oauthExchangingHint")
    : errorMsg || defaultHint;

  return (
    <div className="pcm-form-col">
      <div className="pcm-oauth-box" role="status" aria-live="polite">
        <div className="row-between" style={{ gap: 10 }}>
          <div
            style={{ fontSize: 15, fontWeight: 700, color: "var(--text-ink)" }}
          >
            {titleText}
          </div>
          <span
            className={`pill ${waiting || verifying ? "pill-accent" : "pill-warning"}`}
            style={{ flexShrink: 0 }}
          >
            <Icon
              name={
                verifying ? "refresh" : waiting ? "external" : "alertCircle"
              }
              size={13}
            />
            <span>{badgeText}</span>
          </span>
        </div>

        <div className="text-xs text-muted" style={{ lineHeight: 1.6 }}>
          {bodyHint}
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
          <div className="pcm-oauth-row">
            <span>{t("onboarding.oauthStepBrowserLabel")}</span>
            <span className="pill pill-accent">
              {t("onboarding.oauthStatusReady")}
            </span>
          </div>
          <div className="pcm-oauth-row">
            <span>{t("onboarding.oauthStepConsentLabel")}</span>
            <span
              className={`pill ${
                verifying
                  ? "pill-accent"
                  : waiting
                    ? "pill-neutral"
                    : "pill-warning"
              }`}
            >
              {verifying
                ? t("onboarding.oauthStatusGranted")
                : waiting
                  ? t("onboarding.oauthStatusPending")
                  : t("onboarding.oauthWaitingManual")}
            </span>
          </div>
          <div className="pcm-oauth-row">
            <span>{t("onboarding.oauthStepCallbackLabel")}</span>
            <span
              className={`pill ${verifying ? "pill-accent" : "pill-neutral"}`}
            >
              {verifying
                ? t("onboarding.oauthStatusVerifying")
                : t("onboarding.localEncryptedPill")}
            </span>
          </div>
        </div>

        {!verifying && (
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            {!isOutlook && (
              <button
                type="button"
                className="btn pcm-btn-back"
                onClick={onSwitchAppPassword}
              >
                <Icon name="lock" size={14} />
                <span>{t("onboarding.use16CharAppPwd")}</span>
              </button>
            )}
            <button
              type="button"
              className="btn pcm-btn-back"
              onClick={onOpenOAuthSettings}
            >
              <Icon name="settings" size={14} />
              <span>{t("onboarding.oauthConfigureClientIdBtn")}</span>
            </button>
            {authUrl && (
              <button
                type="button"
                className="btn pcm-btn-back"
                onClick={onCopyLink}
              >
                <Icon name="copy" size={13} />
                <span>{t("onboarding.copyAuthLinkBtn")}</span>
              </button>
            )}
          </div>
        )}
      </div>

      <ProviderConnectInfoBanner
        title={t("onboarding.oauthBrowserCardTitle")}
        description={fallbackBannerDesc}
      />
    </div>
  );
}
