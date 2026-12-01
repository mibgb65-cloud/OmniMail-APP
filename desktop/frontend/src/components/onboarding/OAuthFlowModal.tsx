import { useId } from "react";
import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { openSafeExternalUrl } from "../../state/desktopActions";
import type { ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { OAuthStatusColumn } from "./OAuthStatusColumn";
import { OutlookMailboxConfirm } from "./OutlookMailboxConfirm";
import { PreparationGuideCard } from "./ProbeReportList";
import { proxySettingsOverlay } from "./ProxyProbeActions";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { useOAuthFlowSession } from "./useOAuthFlowSession";

export function OAuthFlowModal({
  provider,
  stage: initialStage,
  restoreTaskId,
}: {
  provider: ProviderId;
  stage: "waiting" | "incomplete";
  restoreTaskId?: string;
}) {
  const { toastStore } = useApp();
  const { lang, t } = useI18n();
  const mailboxFormId = useId();
  const meta = localizeProviderPreset(findProviderCatalogItem(provider), lang);
  const {
    authUrl,
    stage,
    verifyingEmail,
    failurePhase,
    actionKind,
    errorMsg,
    report,
    leaveTo,
    triggerRetry,
  } = useOAuthFlowSession(provider, initialStage, restoreTaskId);
  const verifying = stage === "verifying";
  const isProbeReverify =
    stage === "incomplete" &&
    (failurePhase === "probe" || failurePhase === "vault");
  const confirmMailbox =
    provider === "outlook" &&
    isProbeReverify &&
    actionKind === "outlook_confirm_mailbox";

  return (
    <ProviderConnectShell
      heading={t("onboarding.connectHeading", { provider: meta.name })}
      onClose={() => leaveTo({ type: "none" })}
      onBack={() => leaveTo({ type: "add-account" })}
      primaryAction={
        <button
          type={confirmMailbox ? "submit" : "button"}
          form={confirmMailbox ? mailboxFormId : undefined}
          className="btn btn-primary pcm-btn-connect"
          disabled={verifying}
          onClick={() => {
            if (verifying || confirmMailbox) return;
            if (stage === "waiting" && authUrl) {
              void openSafeExternalUrl(authUrl);
            } else {
              triggerRetry();
            }
          }}
        >
          <Icon
            name={verifying || isProbeReverify ? "refresh" : "external"}
            size={14}
          />
          <span>
            {verifying
              ? t("onboarding.oauthVerifyingPill")
              : confirmMailbox
                ? t("onboarding.oauthOutlookMailboxRetry")
                : isProbeReverify
                  ? t("onboarding.oauthReverifyBtn")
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
          failurePhase={failurePhase}
          actionKind={actionKind}
          report={report}
          mailboxForm={
            confirmMailbox && (
              <OutlookMailboxConfirm
                formId={mailboxFormId}
                initialEmail={verifyingEmail}
                onConfirm={triggerRetry}
              />
            )
          }
          onSwitchAppPassword={() =>
            leaveTo({ type: "provider-guide", provider })
          }
          onOpenOAuthSettings={() =>
            leaveTo({ type: "settings", tab: "accounts" })
          }
          onConfigureProxy={() => leaveTo(proxySettingsOverlay)}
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
