import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { OtpSettings } from "../../../types/settings";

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
      <label>
        {t("otp.account")}
        <input
          className="field-input"
          value={account}
          maxLength={32}
          onChange={(e) => setAccount(e.target.value)}
          spellCheck={false}
        />
      </label>
      <label>
        {t("otp.token")}
        <input
          className="field-input"
          type="password"
          value={token}
          maxLength={512}
          autoComplete="off"
          placeholder={stored ? settings.otpCloudflareTokenMasked : undefined}
          onChange={(e) => setToken(e.target.value)}
        />
      </label>
      {settings.otpCloudflareTokenMasked && (
        <div className="otp-actions">
          {stored && (
            <span className="text-xs text-muted">{t("otp.stored")}</span>
          )}
          <button
            type="button"
            className="btn btn-sm"
            onClick={() => void onClear().then((ok) => ok && setToken(""))}
          >
            {t("otp.clear")}
          </button>
        </div>
      )}
      <details>
        <summary>{t("otp.gateway")}</summary>
        <input
          className="field-input"
          aria-label={t("otp.gateway")}
          value={endpoint}
          maxLength={2048}
          placeholder="http(s)://"
          spellCheck={false}
          onChange={(e) => setEndpoint(e.target.value)}
        />
      </details>
      <div className="otp-actions">
        <button
          type="button"
          className="btn btn-sm"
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
    </fieldset>
  );
}
