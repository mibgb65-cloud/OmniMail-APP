import type { TranslationKey } from "../../i18n";
import type {
  ConnectionTestReport,
  OAuthActionKind,
  OAuthFailurePhase,
} from "../../services/backendClient";
import type { ProviderId } from "../../types/account";
import type { OAuthUiStage } from "./useOAuthFlowSession";

export const OUTLOOK_IMAP_SETTINGS_URL =
  "https://outlook.live.com/mail/0/options/mail/forwarding";
export const MICROSOFT_ALIAS_MANAGE_URL =
  "https://account.live.com/names/manage";
export const GMAIL_IMAP_SETTINGS_URL =
  "https://mail.google.com/mail/u/0/#settings/fwdandpop";

export interface ExternalFixAction {
  url: string;
  labelKey: TranslationKey;
}

export function resolveExternalFixAction(
  actionKind?: OAuthActionKind,
): ExternalFixAction | null {
  if (actionKind === "outlook_enable_imap") {
    return {
      url: OUTLOOK_IMAP_SETTINGS_URL,
      labelKey: "onboarding.oauthOpenOutlookImapBtn",
    };
  }
  if (actionKind === "outlook_manage_alias") {
    return {
      url: MICROSOFT_ALIAS_MANAGE_URL,
      labelKey: "onboarding.oauthOpenMicrosoftAliasBtn",
    };
  }
  if (actionKind === "gmail_enable_imap") {
    return {
      url: GMAIL_IMAP_SETTINGS_URL,
      labelKey: "onboarding.oauthOpenGmailImapBtn",
    };
  }
  return null;
}

export function deriveOAuthHeaderTexts(
  t: (k: TranslationKey, p?: Record<string, string | number>) => string,
  p: {
    provider: ProviderId;
    stage: OAuthUiStage;
    failurePhase?: OAuthFailurePhase;
    report?: ConnectionTestReport | null;
  },
): { titleText: string; badgeText: string; topPillTone: string } {
  const isOutlook = p.provider === "outlook";
  if (p.stage === "verifying") {
    return {
      titleText: t("onboarding.oauthVerifyingTitle"),
      badgeText: t("onboarding.oauthVerifyingPill"),
      topPillTone: "pill-accent",
    };
  }
  if (p.stage === "waiting") {
    return {
      titleText: t("onboarding.oauthWaitingTitle"),
      badgeText: isOutlook
        ? t("onboarding.oauthCallbackListeningLocalhost")
        : t("onboarding.oauthCallbackListening"),
      topPillTone: "pill-accent",
    };
  }
  if (p.failurePhase === "probe" || p.failurePhase === "vault") {
    const failedIdx = (p.report?.steps ?? []).findIndex((s) => !s.ok);
    const badgeText =
      failedIdx === 2
        ? t("onboarding.oauthProbeImapRejectedBadge")
        : failedIdx === 3
          ? t("onboarding.oauthProbeSmtpBlockedBadge")
          : failedIdx >= 0
            ? t("onboarding.oauthProbeStepBlockedBadge", {
                step: failedIdx + 1,
                stage: ["DNS", "TLS", "IMAP", "SMTP"][failedIdx] ?? "IMAP",
              })
            : t("onboarding.oauthStatusProbeFailed");
    return {
      titleText:
        p.failurePhase === "vault"
          ? t("onboarding.oauthVaultFailedTitle")
          : t("onboarding.oauthProbeFailedTitle"),
      badgeText,
      topPillTone: "pill-danger",
    };
  }
  if (p.failurePhase === "config") {
    return {
      titleText: t("onboarding.oauthConfigFailedTitle"),
      badgeText: t("onboarding.oauthWaitingManual"),
      topPillTone: "pill-warning",
    };
  }
  return {
    titleText: t("onboarding.oauthBrowserIncompleteTitle"),
    badgeText: t("onboarding.oauthStatusRetryConsent"),
    topPillTone: "pill-warning",
  };
}
