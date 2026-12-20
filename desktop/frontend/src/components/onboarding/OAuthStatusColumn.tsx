import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import type { ReactNode } from "react";
import { useI18n } from "../../i18n";
import type {
  ConnectionTestReport,
  OAuthActionKind,
  OAuthFailurePhase,
} from "../../services/backendClient";
import { openSafeExternalUrl } from "../../state/desktopActions";
import type { ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { OAuthStepRows } from "./OAuthStepRows";
import {
  deriveOAuthHeaderTexts,
  resolveExternalFixAction,
} from "./oauthStatusDerived";
import { ProbeReportList } from "./ProbeReportList";
import { ProviderConnectInfoBanner } from "./ProviderConnectShell";
import { needsProxyAction, ProxyProbeActions } from "./ProxyProbeActions";
import type { OAuthUiStage } from "./useOAuthFlowSession";

export function OAuthStatusColumn({
  provider,
  stage,
  verifyingEmail,
  authUrl,
  errorMsg,
  failurePhase,
  actionKind,
  report,
  preLaunchSlot,
  mailboxForm,
  onCopyLink,
  onSwitchAppPassword,
  onOpenOAuthSettings,
  onConfigureProxy,
}: {
  provider: ProviderId;
  stage: OAuthUiStage;
  verifyingEmail?: string;
  authUrl: string;
  errorMsg: string;
  failurePhase?: OAuthFailurePhase;
  actionKind?: OAuthActionKind;
  report?: ConnectionTestReport | null;
  preLaunchSlot?: ReactNode;
  mailboxForm?: ReactNode;
  onCopyLink: () => void;
  onSwitchAppPassword: () => void;
  onOpenOAuthSettings: () => void;
  onConfigureProxy?: () => void;
}) {
  const { t, localizeText } = useI18n();
  const waiting = stage === "waiting";
  const preLaunch = waiting && !authUrl;
  const verifying = stage === "verifying";
  const isOutlook = provider === "outlook";
  const isProbeOrVault =
    stage === "incomplete" &&
    (failurePhase === "probe" || failurePhase === "vault");
  const isConfigErr = stage === "incomplete" && failurePhase === "config";

  const derived = deriveOAuthHeaderTexts(t, {
    provider,
    stage,
    failurePhase,
    report,
  });
  const titleText = preLaunch
    ? t("networkProxy.accountOAuthReadyTitle")
    : derived.titleText;
  const badgeText = preLaunch
    ? t("networkProxy.accountOAuthReadyBadge")
    : derived.badgeText;
  const topPillTone = preLaunch ? "pill-neutral" : derived.topPillTone;
  const defaultHint = preLaunch
    ? t("networkProxy.accountOAuthReadyHint")
    : isOutlook
      ? t("onboarding.oauthOutlookDefaultHint")
      : t("onboarding.oauthDefaultHint");
  const fallbackBannerDesc = isOutlook
    ? t("onboarding.oauthOutlookFallbackHint")
    : t("onboarding.oauthFallbackHint");

  const bodyHint = verifying
    ? verifyingEmail
      ? t("onboarding.oauthVerifyingHint", { email: verifyingEmail })
      : t("onboarding.oauthExchangingHint")
    : localizeText(errorMsg) || defaultHint;

  const extFix = isProbeOrVault ? resolveExternalFixAction(actionKind) : null;
  const showAppPwd =
    !isOutlook &&
    (waiting ||
      isConfigErr ||
      actionKind === "gmail_enable_imap" ||
      stage === "incomplete");
  const showCopyBtn =
    Boolean(authUrl) &&
    (waiting || (stage === "incomplete" && failurePhase === "browser_auth"));

  return (
    <div className="pcm-form-col">
      {preLaunchSlot}

      <div className="pcm-oauth-box" role="status" aria-live="polite">
        <div className="row-between" style={{ gap: 10 }}>
          <div
            style={{ fontSize: 15, fontWeight: 700, color: "var(--text-ink)" }}
          >
            {titleText}
          </div>
          <Badge variant="base" className={topPillTone}>
            <Icon
              name={
                verifying ? "refresh" : waiting ? "external" : "alertCircle"
              }
              size={13}
            />
            <span>{badgeText}</span>
          </Badge>
        </div>

        <div className="text-xs text-muted" style={{ lineHeight: 1.6 }}>
          {bodyHint}
        </div>

        {!preLaunch && (
          <OAuthStepRows
            stage={stage}
            isProbeOrVault={isProbeOrVault}
            isConfigErr={isConfigErr}
          />
        )}

        {isProbeOrVault && report && <ProbeReportList report={report} />}
        {mailboxForm}
        {!verifying && needsProxyAction(report, actionKind) && (
          <ProxyProbeActions onConfigure={onConfigureProxy} />
        )}

        {!verifying && (extFix || showAppPwd || isConfigErr || showCopyBtn) && (
          <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
            {extFix && (
              <Button
                variant="base"
                className="pcm-btn-back pcm-btn-ext-fix"
                onClick={() => void openSafeExternalUrl(extFix.url)}
              >
                <Icon name="external" size={14} />
                <span>{`${t(extFix.labelKey)} ↗`}</span>
              </Button>
            )}
            {showAppPwd && (
              <Button
                variant="base"
                className="pcm-btn-back"
                onClick={onSwitchAppPassword}
              >
                <Icon name="lock" size={14} />
                <span>{t("onboarding.use16CharAppPwd")}</span>
              </Button>
            )}
            {isConfigErr && (
              <Button
                variant="base"
                className="pcm-btn-back"
                onClick={onOpenOAuthSettings}
              >
                <Icon name="settings" size={14} />
                <span>{t("onboarding.oauthConfigureClientIdBtn")}</span>
              </Button>
            )}
            {showCopyBtn && (
              <Button
                variant="base"
                className="pcm-btn-back"
                onClick={onCopyLink}
              >
                <Icon name="copy" size={13} />
                <span>{t("onboarding.copyAuthLinkBtn")}</span>
              </Button>
            )}
          </div>
        )}
      </div>

      {!preLaunch && (
        <ProviderConnectInfoBanner
          title={t("onboarding.oauthBrowserCardTitle")}
          description={fallbackBannerDesc}
        />
      )}
    </div>
  );
}
