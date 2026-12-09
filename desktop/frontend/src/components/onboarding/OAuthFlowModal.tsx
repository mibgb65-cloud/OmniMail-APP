import { useId, useState } from "react";
import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import {
  inheritedProxy,
  type OAuthProxyOptions,
} from "../../services/accountProxyApi";
import { useApp } from "../../state/AppContext";
import type { ProviderId } from "../../types/account";
import type { OverlayModal } from "../../types/ui";
import {
  OAuthPreLaunchFields,
  OAuthPrimaryConnectButton,
} from "./OAuthPreLaunchFields";
import { OAuthStatusColumn } from "./OAuthStatusColumn";
import { OutlookMailboxConfirm } from "./OutlookMailboxConfirm";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { useOAuthFlowSession } from "./useOAuthFlowSession";

export function OAuthFlowModal({
  provider,
  stage: initialStage,
  overlay,
}: {
  provider: ProviderId;
  stage: "waiting" | "incomplete";
  overlay: Extract<OverlayModal, { type: "oauth-flow" }>;
}) {
  const { toastStore, workspace } = useApp();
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
    restoredDraft,
  } = useOAuthFlowSession(
    provider,
    initialStage,
    overlay.restoreTaskId,
    overlay.accountId,
  );

  const accountId = overlay.accountId ?? restoredDraft?.accountId;
  const [proxy, setProxy] = useState(
    () => overlay.proxy ?? restoredDraft?.proxy ?? inheritedProxy,
  );
  const [email, setEmail] = useState(() => restoredDraft?.email ?? "");
  const [dirtyWhileWaiting, setDirtyWhileWaiting] = useState(false);
  const [proxyOpenSignal, setProxyOpenSignal] = useState(0);

  const hasDedicatedPeer = (workspace?.accounts ?? []).some(
    (a) => a.provider === provider && a.proxyMode === "custom",
  );
  const requiresEmail =
    !accountId && hasDedicatedPeer && proxy.mode !== "custom";
  const emailReady = !requiresEmail || email.trim().includes("@");

  const start = (mailboxHint?: string, isConfirmMailbox = false) => {
    setDirtyWhileWaiting(false);
    const opts: OAuthProxyOptions = accountId ? { accountId } : { proxy };
    if (isConfirmMailbox) opts.confirmMailbox = true;
    triggerRetry(mailboxHint ?? email.trim(), opts);
  };

  const verifying = stage === "verifying";
  const isProbeReverify =
    stage === "incomplete" &&
    (failurePhase === "probe" || failurePhase === "vault");
  const confirmMailbox =
    provider === "outlook" &&
    isProbeReverify &&
    actionKind === "outlook_confirm_mailbox";
  const canReopenExistingUrl =
    stage === "waiting" && Boolean(authUrl) && !dirtyWhileWaiting;

  return (
    <ProviderConnectShell
      heading={t("onboarding.connectHeading", { provider: meta.name })}
      onClose={() => leaveTo({ type: "none" })}
      onBack={() => leaveTo({ type: "add-account" })}
      primaryAction={
        <OAuthPrimaryConnectButton
          verifying={verifying}
          confirmMailbox={confirmMailbox}
          isProbeReverify={isProbeReverify}
          canReopenExistingUrl={canReopenExistingUrl}
          mailboxFormId={mailboxFormId}
          authUrl={authUrl}
          accountId={accountId}
          proxy={proxy}
          emailReady={emailReady}
          onStart={start}
        />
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
          preLaunchSlot={
            !accountId &&
            !verifying && (
              <OAuthPreLaunchFields
                showEmailField={!confirmMailbox}
                requiresEmail={requiresEmail}
                email={email}
                emailPlaceholder={meta.emailPlaceholder}
                proxy={proxy}
                proxyOpenSignal={proxyOpenSignal}
                onEmailChange={(val) => {
                  setEmail(val);
                  if (authUrl) setDirtyWhileWaiting(true);
                }}
                onProxyChange={(next) => {
                  setProxy(next);
                  if (authUrl) setDirtyWhileWaiting(true);
                }}
              />
            )
          }
          mailboxForm={
            confirmMailbox && (
              <OutlookMailboxConfirm
                formId={mailboxFormId}
                initialEmail={verifyingEmail ?? ""}
                onConfirm={(confirmed) => start(confirmed, true)}
              />
            )
          }
          onSwitchAppPassword={() =>
            leaveTo({ type: "provider-guide", provider, proxy })
          }
          onOpenOAuthSettings={() =>
            leaveTo({ type: "settings", tab: "accounts" })
          }
          onConfigureProxy={() =>
            accountId
              ? leaveTo({
                  type: "settings",
                  tab: "accounts",
                  accountId,
                  focusProxy: true,
                })
              : setProxyOpenSignal((n) => n + 1)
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
