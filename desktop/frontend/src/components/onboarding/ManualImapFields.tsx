import { useId } from "react";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import type { ProviderId } from "../../types/account";
import { CustomSelect } from "../common/CustomSelect";
import { PasswordInput } from "../common/PasswordInput";
import {
  AccountDisplayNameField,
  MxDetectedBanner,
} from "./AccountNamingWidgets";

export interface ManualImapFormState {
  displayName: string;
  email: string;
  password: string;
  imapHost: string;
  imapPort: string;
  smtpHost: string;
  smtpPort: string;
  security: string;
}

export function ManualImapFields({
  val,
  effectiveProvider = "imap",
  detectedMxHost,
  detectedProviderLabel,
  onChange,
  onDisplayNameChange,
  onEmailBlur,
}: {
  val: ManualImapFormState;
  effectiveProvider?: ProviderId;
  detectedMxHost?: string;
  detectedProviderLabel?: string;
  onChange: (patch: Partial<ManualImapFormState>) => void;
  onDisplayNameChange: (next: string) => void;
  onEmailBlur: (email: string) => void;
}) {
  const { t } = useI18n();
  const emailInputId = useId();
  const securityOptions = [
    {
      value: "SSL/TLS",
      label: "SSL / TLS",
      hint: t("onboarding.secRecommended993"),
    },
    { value: "STARTTLS", label: "STARTTLS", hint: "143/587" },
    {
      value: "NONE",
      label: t("onboarding.secNoneLabel"),
      hint: t("onboarding.secNoneHint"),
    },
  ];

  return (
    <>
      <div className="pcm-field">
        <div className="pcm-label-row">
          <Label htmlFor={emailInputId} className="pcm-label">
            {t("onboarding.emailAddressLabel")}
          </Label>
          {detectedMxHost && detectedProviderLabel && (
            <MxDetectedBanner
              mxHost={detectedMxHost}
              providerLabel={detectedProviderLabel}
            />
          )}
        </div>
        <Input
          type="email"
          id={emailInputId}
          value={val.email}
          onChange={(e) => onChange({ email: e.target.value })}
          onBlur={(e) => onEmailBlur(e.target.value)}
          placeholder={t("onboarding.fullEmailPlaceholder")}
        />
      </div>

      <div className="pcm-field">
        <Label className="pcm-label">{t("onboarding.appPwdLabel")}</Label>
        <PasswordInput
          value={val.password}
          onChange={(password) => onChange({ password })}
          badgeText={t("onboarding.localEncryptedPill")}
          placeholder={t("onboarding.dpapiVaultPlaceholder")}
          ariaLabel={t("onboarding.appPwdAria")}
        />
      </div>

      <AccountDisplayNameField
        provider={effectiveProvider}
        email={val.email}
        value={val.displayName}
        onChange={onDisplayNameChange}
      />

      <div className="pcm-server-panel">
        <div className="pcm-field">
          <Label className="pcm-label">{t("onboarding.imapServerLabel")}</Label>
          <Input
            value={val.imapHost}
            onChange={(e) => onChange({ imapHost: e.target.value })}
            placeholder="imap.company.example"
          />
        </div>
        <div className="pcm-field">
          <Label className="pcm-label">{t("onboarding.imapPortLabel")}</Label>
          <Input
            inputMode="numeric"
            value={val.imapPort}
            onChange={(e) => onChange({ imapPort: e.target.value })}
          />
        </div>
      </div>

      <div className="pcm-grid-smtp">
        <div className="pcm-field">
          <Label className="pcm-label">{t("onboarding.smtpServerLabel")}</Label>
          <Input
            value={val.smtpHost}
            onChange={(e) => onChange({ smtpHost: e.target.value })}
            placeholder="smtp.company.example"
          />
        </div>
        <div className="pcm-field">
          <Label className="pcm-label">{t("onboarding.smtpPortLabel")}</Label>
          <Input
            inputMode="numeric"
            value={val.smtpPort}
            onChange={(e) => onChange({ smtpPort: e.target.value })}
          />
        </div>
        <div className="pcm-field">
          <Label className="pcm-label">
            {t("onboarding.encryptionModeLabel")}
          </Label>
          <CustomSelect
            mono
            fullWidth
            minMenuWidth={216}
            value={val.security}
            options={securityOptions}
            ariaLabel={t("onboarding.encryptionModeLabel")}
            onChange={(next) =>
              onChange({
                security: next,
                smtpPort:
                  next === "STARTTLS"
                    ? "587"
                    : next === "SSL/TLS"
                      ? "465"
                      : val.smtpPort,
              })
            }
          />
        </div>
      </div>
    </>
  );
}
