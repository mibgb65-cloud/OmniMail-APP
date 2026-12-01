import { useState } from "react";
import { useI18n } from "../../i18n";
import type { ConnectionTestReport } from "../../services/backendClient";
import type { ProviderCatalogItem, ProviderId } from "../../types/account";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { Icon } from "../common/Icon";
import { PasswordInput } from "../common/PasswordInput";
import {
  AccountDisplayNameField,
  MxDetectedBanner,
} from "./AccountNamingWidgets";
import {
  ProviderConnectInfoBanner,
  resolveSecretLabelKey,
} from "./ProviderConnectShell";
import { needsProxyAction, ProxyProbeActions } from "./ProxyProbeActions";

export interface ProviderGuideFormProps {
  provider: ProviderId;
  meta: ProviderCatalogItem;
  email: string;
  accountName: string;
  secret: string;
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
  const [serverOpen, setServerOpen] = useState(
    () =>
      p.imapHost !== p.meta.defaultImapHost ||
      p.imapPort !== (p.meta.defaultImapPort || 993) ||
      p.smtpHost !== p.meta.defaultSmtpHost ||
      p.smtpPort !== (p.meta.defaultSmtpPort || 465),
  );
  const secretLabel = t(resolveSecretLabelKey(p.provider));
  const showHandshake = p.status !== "idle" || Boolean(p.report);

  return (
    <div className="pcm-form-col">
      <div className="pcm-field">
        <div className="pcm-label-row">
          <label className="pcm-label">
            {t("onboarding.emailAddressLabel")}
          </label>
          {p.detectedMxHost && p.detectedProviderLabel && (
            <MxDetectedBanner
              mxHost={p.detectedMxHost}
              providerLabel={p.detectedProviderLabel}
            />
          )}
        </div>
        <input
          type="email"
          className="input"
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
        <label className="pcm-label">{secretLabel}</label>
        <PasswordInput
          value={p.secret}
          onChange={p.onSecretChange}
          badgeText={t("onboarding.localEncryptedPill")}
          placeholder={t("onboarding.secretInputPlaceholder")}
          ariaLabel={secretLabel}
        />
      </div>

      <div className="pcm-field">
        <label className="pcm-label">{t("onboarding.serverConfigLabel")}</label>
        <button
          type="button"
          className="pcm-server-toggle"
          aria-expanded={serverOpen}
          data-open={serverOpen ? "true" : "false"}
          onClick={() => setServerOpen((v) => !v)}
        >
          <span className="truncate">
            {t("onboarding.serverConfigToggle", { provider: p.meta.name })}
          </span>
          <span className="pcm-server-chevron" aria-hidden="true">
            <Icon name="chevronDown" size={15} />
          </span>
        </button>

        {serverOpen && (
          <div className="pcm-server-panel">
            <div className="pcm-field">
              <label className="pcm-label">
                {t("onboarding.imapHostFieldLabel")}
              </label>
              <input
                className="input"
                value={p.imapHost}
                onChange={(e) => p.onImapHostChange(e.target.value)}
              />
            </div>
            <div className="pcm-field">
              <label className="pcm-label">
                {t("onboarding.imapPortLabel")}
              </label>
              <input
                className="input"
                inputMode="numeric"
                value={String(p.imapPort)}
                onChange={(e) =>
                  p.onImapPortChange(Number(e.target.value.trim()) || 993)
                }
              />
            </div>
            <div className="pcm-field">
              <label className="pcm-label">
                {t("onboarding.smtpHostFieldLabel")}
              </label>
              <input
                className="input"
                value={p.smtpHost}
                onChange={(e) => p.onSmtpHostChange(e.target.value)}
              />
            </div>
            <div className="pcm-field">
              <label className="pcm-label">
                {t("onboarding.smtpPortLabel")}
              </label>
              <input
                className="input"
                inputMode="numeric"
                value={String(p.smtpPort)}
                onChange={(e) =>
                  p.onSmtpPortChange(Number(e.target.value.trim()) || 465)
                }
              />
            </div>
          </div>
        )}
      </div>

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
