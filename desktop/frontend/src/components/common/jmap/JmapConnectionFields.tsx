import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useId, useState } from "react";
import { useI18n } from "../../../i18n";
import { CustomSelect } from "../CustomSelect";
import { Icon } from "../Icon";
import { PasswordInput } from "../PasswordInput";
import { validJmapEndpoint, type JmapConnection } from "./jmapConnection";

export function JmapConnectionFields({
  value,
  secret,
  fastmail,
  editing,
  onChange,
  onSecretChange,
}: {
  value: JmapConnection;
  secret: string;
  fastmail?: boolean;
  editing?: boolean;
  onChange: (next: JmapConnection) => void;
  onSecretChange: (secret: string) => void;
}) {
  const { t } = useI18n();
  const id = useId();
  const [showEndpoint, setShowEndpoint] = useState(!fastmail || editing);
  const basic = value.authMode === "basic";
  const secretLabel = t(basic ? "jmap.password" : "jmap.apiToken");
  const username = value.username;
  return (
    <div className="jmap-fields">
      <div className="pcm-field">
        <span className="pcm-label">{t("jmap.authMode")}</span>
        {fastmail ? (
          <span className="jmap-protocol-badge">{t("jmap.token")}</span>
        ) : (
          <CustomSelect
            ariaLabel={t("jmap.authMode")}
            fullWidth
            value={value.authMode}
            options={[
              { value: "token", label: t("jmap.token") },
              { value: "basic", label: t("jmap.basic") },
            ]}
            onChange={(mode) => {
              onSecretChange("");
              onChange({
                ...value,
                authMode: mode === "basic" ? "basic" : "token",
              });
            }}
          />
        )}
      </div>
      {basic && (
        <Label className="pcm-field jmap-reveal">
          <span className="pcm-label">{t("jmap.username")}</span>
          <Input
            autoComplete="username"
            maxLength={512}
            value={username}
            onChange={(e) => onChange({ ...value, username: e.target.value })}
          />
          <span className="text-xs text-muted">{t("jmap.usernameHint")}</span>
        </Label>
      )}
      <div className="pcm-field">
        <span className="pcm-label">{secretLabel}</span>
        <PasswordInput
          ariaLabel={secretLabel}
          maxLength={4096}
          value={secret}
          onChange={onSecretChange}
          badgeText={t("onboarding.localEncryptedPill")}
          placeholder={
            editing
              ? t("jmap.newCredential")
              : t(basic ? "jmap.enterPassword" : "jmap.enterToken")
          }
        />
      </div>
      {fastmail && (
        <Button
          variant="plain"
          className="pcm-server-toggle"
          aria-expanded={showEndpoint}
          aria-controls={id}
          onClick={() => setShowEndpoint(!showEndpoint)}
        >
          {t("jmap.advanced")} <Icon name="chevronDown" size={14} />
        </Button>
      )}
      <div id={id} hidden={!showEndpoint}>
        <Label className="pcm-field jmap-reveal">
          <span className="pcm-label">{t("jmap.session")}</span>
          <Input
            type="url"

            maxLength={4096}
            spellCheck={false}
            aria-invalid={!validJmapEndpoint(value.sessionUrl)}
            placeholder={t("jmap.endpointPlaceholder")}
            value={value.sessionUrl}
            onChange={(e) => onChange({ ...value, sessionUrl: e.target.value })}
          />
          {!fastmail && (
            <span className="text-xs text-muted">
              {t("jmap.discoveryHint")}
            </span>
          )}
        </Label>
      </div>
      {showEndpoint && (
        <Label className="pcm-field jmap-reveal">
          <span className="pcm-label">{t("jmap.fingerprint")}</span>
          <Input
            inputMode="text"
            spellCheck={false}
            maxLength={95}
            value={value.certFingerprint ?? ""}
            onChange={(e) =>
              onChange({ ...value, certFingerprint: e.target.value })
            }
          />
          <span className="text-xs text-muted">
            {t("jmap.fingerprintHint")}
          </span>
        </Label>
      )}
    </div>
  );
}
