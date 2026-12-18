import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { OtpSettings } from "../../../types/settings";
import { Icon } from "../../common/Icon";
import { PasswordInput } from "../../common/PasswordInput";

export function OtpCloudFields({
  settings,
  busy,
  onConfig,
  onClear,
}: {
  settings: OtpSettings;
  busy: boolean;
  onConfig: (
    action: "save" | "test",
    account: string,
    endpoint: string,
    token: string,
  ) => Promise<boolean>;
  onClear: () => Promise<boolean>;
}) {
  const { t } = useI18n();
  const [account, setAccount] = useState(settings.otpCloudflareAccountId);
  const [endpoint, setEndpoint] = useState(settings.otpCloudflareEndpoint);
  const [token, setToken] = useState("");
  const [showGateway, setShowGateway] = useState(
    Boolean(settings.otpCloudflareEndpoint),
  );
  const stored =
    Boolean(settings.otpCloudflareTokenMasked) &&
    settings.otpCloudflareAccountId === account &&
    settings.otpCloudflareEndpoint === endpoint;

  const run = async (action: "save" | "test") => {
    if (
      (await onConfig(action, account.trim(), endpoint.trim(), token.trim())) &&
      action === "save"
    )
      setToken("");
  };

  return (
    <fieldset className="otp-cloud-fields" disabled={busy}>
      <Label className="settings-row">
        <span className="settings-field-title">{t("otp.account")}</span>
        <Input
          variant="plain"
          className="field-input ai-provider-mono"
          value={account}
          placeholder={t("otp.accountHint")}
          maxLength={32}
          onChange={(e) => setAccount(e.target.value)}
          spellCheck={false}
        />
      </Label>
      <div className="settings-row">
        <div className="otp-field-head">
          <span className="settings-field-title">{t("otp.token")}</span>
          {stored && (
            <span className="text-xs text-muted">{t("otp.stored")}</span>
          )}
        </div>
        <PasswordInput
          value={token}
          onChange={setToken}
          disabled={busy}
          maxLength={512}
          ariaLabel={t("otp.token")}
          placeholder={
            stored ? t("settings.savedKeyPlaceholder") : t("otp.tokenHint")
          }
        />
      </div>

      {showGateway && (
        <Label className="settings-row">
          <span className="settings-field-title">{t("otp.gateway")}</span>
          <Input
            variant="plain"
            className="field-input ai-provider-mono"
            aria-label={t("otp.gateway")}
            value={endpoint}
            maxLength={2048}
            placeholder="https://gateway.example.com"
            spellCheck={false}
            onChange={(e) => setEndpoint(e.target.value)}
          />
        </Label>
      )}

      <div className="otp-cloud-footer">
        <Button
          variant="plain"
          className="otp-gateway-toggle"
          aria-expanded={showGateway}
          onClick={() => setShowGateway((v) => !v)}
        >
          <Icon name={showGateway ? "chevronDown" : "chevronRight"} size={13} />
          <span>{t("otp.gateway")}</span>
        </Button>

        <div className="settings-actions">
          {settings.otpCloudflareTokenMasked && (
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void onClear().then((ok) => ok && setToken(""))}
            >
              {t("otp.clear")}
            </Button>
          )}
          <Button
            variant="secondary"
            size="sm"
            onClick={() => void run("test")}
          >
            {t("otp.test")}
          </Button>
          <Button size="sm" onClick={() => void run("save")}>
            {t("otp.save")}
          </Button>
        </div>
      </div>
    </fieldset>
  );
}
