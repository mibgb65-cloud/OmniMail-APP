import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { openSafeExternalUrl } from "../../state/desktopActions";
import type { ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { OAuthStatusColumn } from "./OAuthStatusColumn";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { useOAuthFlowSession } from "./useOAuthFlowSession";

export function OAuthFlowModal({
  provider,
  stage: initialStage,
}: {
  provider: ProviderId;
  stage: "waiting" | "incomplete";
}) {
  const { toastStore } = useApp();
  const { lang, t } = useI18n();
  const meta = localizeProviderPreset(findProviderCatalogItem(provider), lang);
  const {
    authUrl,
    stage,
    verifyingEmail,
    errorMsg,
    isCompleted,
    leaveTo,
    triggerRetry,
  } = useOAuthFlowSession(provider, initialStage);
  const verifying = stage === "verifying";

  return (
    <ProviderConnectShell
      heading={t("onboarding.connectHeading", { provider: meta.name })}
      onClose={() => leaveTo({ type: "none" })}
      onBack={() => leaveTo({ type: "add-account" })}
      primaryAction={
        <button
          type="button"
          className="btn btn-primary pcm-btn-connect"
          disabled={verifying}
          onClick={() => {
            if (isCompleted() || verifying) return;
            if (authUrl) void openSafeExternalUrl(authUrl);
            else triggerRetry();
          }}
        >
          <Icon name={verifying ? "refresh" : "external"} size={14} />
          <span>
            {verifying
              ? t("onboarding.oauthVerifyingPill")
              : t("onboarding.reopenBrowser")}
          </span>
        </button>
      }
    >
      <ProviderSummaryCard
        provider={provider}
        name={meta.name}
        domainHint={meta.domainHint}
        mode="oauth"
      />
      <div className="pcm-columns">
        <PreparationGuideCard
          provider={provider}
          steps={meta.oauthSteps ?? meta.steps}
          officialGuideUrl={meta.officialGuideUrl}
        />
        <OAuthStatusColumn
          provider={provider}
          stage={stage}
          verifyingEmail={verifyingEmail}
          authUrl={authUrl}
          errorMsg={errorMsg}
          onSwitchAppPassword={() =>
            leaveTo({ type: "provider-guide", provider })
          }
          onOpenOAuthSettings={() =>
            leaveTo({ type: "settings", tab: "accounts" })
          }
          onCopyLink={() => {
            void navigator.clipboard?.writeText(authUrl);
            toastStore.pushToast({
              tone: "info",
              title: t("toasts.copiedAuthUrl"),
            });
          }}
        />
      </div>
    </ProviderConnectShell>
  );
}
