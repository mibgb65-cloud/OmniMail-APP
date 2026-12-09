import { useState } from "react";
import { isEnterpriseProviderId } from "../../data/providers";
import { useI18n } from "../../i18n";
import {
  validProxyDraft,
  type AccountProxy,
} from "../../services/accountProxyApi";
import type { ProviderId } from "../../types/account";
import { AsyncActionButton } from "../common/AsyncActionButton";
import { SidebarLivePreviewCard } from "./AccountNamingWidgets";
import { JmapGuideForm } from "./JmapGuideForm";
import { PreparationGuideCard } from "./ProbeReportList";
import {
  ProviderConnectShell,
  ProviderSummaryCard,
} from "./ProviderConnectShell";
import { ProviderGuideForm } from "./ProviderGuideForm";
import { useProviderGuideController } from "./useProviderGuideController";

export function ProviderGuideModal({
  provider,
  restoreTaskId,
  initialProxy,
}: {
  provider: ProviderId;
  restoreTaskId?: string;
  initialProxy?: AccountProxy;
}) {
  const { t } = useI18n();
  const c = useProviderGuideController(provider, restoreTaskId, initialProxy);
  const [proxyOpenSignal, setProxyOpenSignal] = useState(0);
  const isEnterprise = isEnterpriseProviderId(provider);
  const handleConfigureProxy = () => setProxyOpenSignal((n) => n + 1);

  return (
    <ProviderConnectShell
      heading={t("onboarding.connectHeading", { provider: c.meta.name })}
      badgeText={
        c.isJmap
          ? c.meta.badgeText
          : isEnterprise
            ? t("onboarding.connectBadgeEnterprise")
            : undefined
      }
      subtitle={
        isEnterprise ? t("onboarding.connectSubtitleEnterprise") : undefined
      }
      backDisabled={c.status === "loading" || c.status === "success"}
      onClose={() => c.workspace.setOverlay({ type: "none" })}
      onBack={() => c.workspace.setOverlay({ type: "add-account" })}
      primaryAction={
        <AsyncActionButton
          className="pcm-btn-connect"
          idleIcon="check"
          status={c.status}
          disabled={!c.formReady || !validProxyDraft(c.proxy)}
          idleLabel={t("onboarding.testAndConnectBtn")}
          loadingLabel={c.stepLabel || t("common.handshakeRunningIdle")}
          successLabel={t("onboarding.testAndConnectSuccess")}
          errorLabel={t("onboarding.testAndConnectError")}
          onClick={() => void c.handleTestAndConnect()}
        />
      }
    >
      <ProviderSummaryCard
        provider={provider}
        name={c.meta.name}
        domainHint={c.meta.domainHint}
        mode="tls"
        pillLabel={c.isJmap ? "JMAP · HTTPS" : undefined}
      />

      <div className="pcm-columns">
        <PreparationGuideCard
          provider={provider}
          steps={c.meta.steps}
          officialGuideUrl={c.meta.officialGuideUrl}
          previewSlot={
            <SidebarLivePreviewCard
              provider={provider}
              displayName={c.accountName}
              email={c.email}
              placeholderEmail={c.meta.emailPlaceholder}
            />
          }
        />
        {c.isJmap ? (
          <JmapGuideForm
            provider={provider}
            meta={c.meta}
            email={c.email}
            accountName={c.accountName}
            secret={c.secret}
            proxy={c.proxy}
            proxyOpenSignal={proxyOpenSignal}
            status={c.status}
            report={c.report}
            connection={c.jmap}
            onConnectionChange={c.bindField(c.setJmap)}
            onEmailChange={c.bindField(c.setEmail)}
            onAccountNameChange={(next) => {
              c.setUserEditedName(true);
              c.bindField(c.setAccountName)(next);
            }}
            onSecretChange={c.bindField(c.setSecret)}
            onProxyChange={c.bindField(c.setProxy)}
            onStepLabelChange={c.setStepLabel}
            onConfigureProxy={handleConfigureProxy}
          />
        ) : (
          <ProviderGuideForm
            provider={provider}
            meta={c.meta}
            email={c.email}
            accountName={c.accountName}
            secret={c.secret}
            proxy={c.proxy}
            proxyOpenSignal={proxyOpenSignal}
            imapHost={c.imapHost}
            imapPort={c.imapPort}
            smtpHost={c.smtpHost}
            smtpPort={c.smtpPort}
            detectedMxHost={c.detectedMx?.[0]}
            detectedProviderLabel={c.detectedMx?.[1]}
            status={c.status}
            report={c.report}
            onEmailChange={c.bindField(c.setEmail)}
            onEmailBlur={(val) => void c.autoResolveEmail(val)}
            onAccountNameChange={(next) => {
              c.setUserEditedName(true);
              c.bindField(c.setAccountName)(next);
            }}
            onSecretChange={c.bindField(c.setSecret)}
            onProxyChange={c.bindField(c.setProxy)}
            onImapHostChange={c.bindField(c.setImapHost)}
            onImapPortChange={c.bindField(c.setImapPort)}
            onSmtpHostChange={c.bindField(c.setSmtpHost)}
            onSmtpPortChange={c.bindField(c.setSmtpPort)}
            onStepLabelChange={c.setStepLabel}
            onConfigureProxy={handleConfigureProxy}
            onSwitchOAuth={() =>
              c.workspace.setOverlay({
                type: "oauth-flow",
                provider,
                stage: "waiting",
                proxy: c.proxy,
              })
            }
          />
        )}
      </div>
    </ProviderConnectShell>
  );
}
