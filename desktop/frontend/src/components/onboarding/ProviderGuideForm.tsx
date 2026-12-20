import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import type { AccountProxy } from "../../services/accountProxyApi";
import type { ConnectionTestReport } from "../../services/backendClient";
import type { ProviderCatalogItem, ProviderId } from "../../types/account";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { PasswordInput } from "../common/PasswordInput";
import {
  AccountDisplayNameField,
  MxDetectedBanner,
} from "./AccountNamingWidgets";
import { AccountProxyCollapsible } from "./AccountProxyCollapsible";
import {
  ProviderConnectInfoBanner,
  resolveSecretLabelKey,
} from "./ProviderConnectShell";
import { ProviderServerConfigCollapsible } from "./ProviderServerConfigCollapsible";
import { needsProxyAction, ProxyProbeActions } from "./ProxyProbeActions";

export interface ProviderGuideFormProps {
  provider: ProviderId;
  meta: ProviderCatalogItem;
  email: string;
  accountName: string;
  secret: string;
  proxy: AccountProxy;
  proxyOpenSignal?: number;
  imapHost: string;
  imapPort: number;
  smtpHost: string;
  smtpPort: number;
  detectedMxHost?: string;
  detectedProviderLabel?: string;
  status: AsyncActionStatus;
  report: ConnectionTestReport | null;
  onEmailChange: (next: string) => void;
  onEmailBlur: (next: string) => void;
  onAccountNameChange: (next: string) => void;
  onSecretChange: (next: string) => void;
  onProxyChange: (next: AccountProxy) => void;
  onImapHostChange: (next: string) => void;
  onImapPortChange: (next: number) => void;
  onSmtpHostChange: (next: string) => void;
  onSmtpPortChange: (next: number) => void;
  onStepLabelChange: (label: string) => void;
  onConfigureProxy?: () => void;
  onSwitchOAuth?: () => void;
}

export function ProviderGuideForm(p: ProviderGuideFormProps) {
  const { t } = useI18n();
  const secretLabel = t(resolveSecretLabelKey(p.provider));
  const showHandshake = p.status !== "idle" || Boolean(p.report);

  return (
    <div className="pcm-form-col">
      <div className="pcm-field">
        <div className="pcm-label-row">
          <Label className="pcm-label">
            {t("onboarding.emailAddressLabel")}
          </Label>
          {p.detectedMxHost && p.detectedProviderLabel && (
            <MxDetectedBanner
              mxHost={p.detectedMxHost}
              providerLabel={p.detectedProviderLabel}
            />
          )}
        </div>
        <Input
          type="email"

          value={p.email}
          onChange={(e) => p.onEmailChange(e.target.value)}
          onBlur={(e) => p.onEmailBlur(e.target.value)}
          placeholder={
            p.meta.emailPlaceholder || t("onboarding.fullEmailPlaceholder")
          }
        />
      </div>

      <AccountDisplayNameField
        provider={p.provider}
        email={p.email}
        value={p.accountName}
        onChange={p.onAccountNameChange}
      />

      <div className="pcm-field">
        <Label className="pcm-label">{secretLabel}</Label>
        <PasswordInput
          value={p.secret}
          onChange={p.onSecretChange}
          badgeText={t("onboarding.localEncryptedPill")}
          placeholder={t("onboarding.secretInputPlaceholder", { secretLabel })}
          ariaLabel={secretLabel}
        />
      </div>

      <ProviderServerConfigCollapsible
        meta={p.meta}
        imapHost={p.imapHost}
        imapPort={p.imapPort}
        smtpHost={p.smtpHost}
        smtpPort={p.smtpPort}
        onImapHostChange={p.onImapHostChange}
        onImapPortChange={p.onImapPortChange}
        onSmtpHostChange={p.onSmtpHostChange}
        onSmtpPortChange={p.onSmtpPortChange}
      />

      <AccountProxyCollapsible
        value={p.proxy}
        openSignal={p.proxyOpenSignal}
        disabled={p.status === "loading"}
        onChange={p.onProxyChange}
      />

      {showHandshake ? (
        <HandshakeSteps
          running={p.status === "loading"}
          report={p.report}
          endpointHint={`${p.imapHost.trim()}:${p.imapPort}`}
          onStepLabelChange={p.onStepLabelChange}
        />
      ) : (
        <ProviderConnectInfoBanner
          description={t("onboarding.namingInfoNote")}
        />
      )}
      {p.status !== "loading" && p.report && !p.report.ok && (
        <ProxyProbeActions
          onConfigure={
            needsProxyAction(p.report) ? p.onConfigureProxy : undefined
          }
          onOAuth={
            p.provider === "gmail" &&
            p.report.steps?.find((s) => !s.ok)?.stage === "smtp"
              ? p.onSwitchOAuth
              : undefined
          }
        />
      )}
    </div>
  );
}
