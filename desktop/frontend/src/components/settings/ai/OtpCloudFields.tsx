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
      <div className="otp-cloud-grid">
        <label className="otp-field">
          <span className="otp-field-label">{t("otp.account")}</span>
          <input
            className="field-input ai-provider-mono"
            value={account}
            maxLength={32}
            onChange={(e) => setAccount(e.target.value)}
            spellCheck={false}
          />
        </label>
        <div className="otp-field">
          <div className="otp-field-head">
            <span className="otp-field-label">{t("otp.token")}</span>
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
            placeholder={stored ? settings.otpCloudflareTokenMasked : undefined}
          />
        </div>
      </div>

      {showGateway && (
        <label className="otp-field">
          <span className="otp-field-label">{t("otp.gateway")}</span>
          <input
            className="field-input ai-provider-mono"
            aria-label={t("otp.gateway")}
            value={endpoint}
            maxLength={2048}
            placeholder="https://..."
            spellCheck={false}
            onChange={(e) => setEndpoint(e.target.value)}
          />
        </label>
      )}

      <div className="otp-cloud-footer">
        <button
          type="button"
          className="otp-gateway-toggle"
          aria-expanded={showGateway}
          onClick={() => setShowGateway((v) => !v)}
        >
          <Icon name={showGateway ? "chevronDown" : "chevronRight"} size={13} />
          <span>{t("otp.gateway")}</span>
        </button>

        <div className="otp-actions">
          {settings.otpCloudflareTokenMasked && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void onClear().then((ok) => ok && setToken(""))}
            >
              {t("otp.clear")}
            </button>
          )}
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => void run("test")}
          >
            {t("otp.test")}
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            onClick={() => void run("save")}
          >
            {t("otp.save")}
          </button>
        </div>
      </div>
    </fieldset>
  );
}
