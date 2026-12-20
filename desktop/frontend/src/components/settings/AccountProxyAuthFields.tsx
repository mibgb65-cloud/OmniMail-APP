import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useState } from "react";
import { useI18n } from "../../i18n";
import type { AccountProxy } from "../../services/accountProxyApi";
import { Icon } from "../common/Icon";
import { PasswordInput } from "../common/PasswordInput";

export function AccountProxyAuthFields({
  value,
  disabled,
  onChange,
}: {
  value: AccountProxy;
  disabled?: boolean;
  onChange: (next: AccountProxy) => void;
}) {
  const { t } = useI18n();
  const hasSavedPwd =
    Boolean(value.hasPassword || value.copyFromAccountId) &&
    !value.clearPassword;
  const [open, setOpen] = useState(() =>
    Boolean(value.username?.trim() || value.password || value.hasPassword),
  );
  const showFields =
    open ||
    Boolean(value.username?.trim() || value.password || value.hasPassword);
  const missingUser = Boolean(value.password && !(value.username ?? "").trim());

  return (
    <div className="col gap-8">
      <div className="account-proxy-auth-head">
        <Button
          variant="secondary"
          size="sm"
          disabled={disabled}
          aria-expanded={showFields}
          onClick={() => setOpen((prev) => !prev)}
        >
          <Icon name="lock" size={13} />
          <span>{t("networkProxy.accountAuthToggle")}</span>
          <Icon name="chevronDown" size={12} />
        </Button>
        {hasSavedPwd && (
          <Button
            variant="secondary"
            size="sm"
            disabled={disabled}
            onClick={() =>
              onChange({
                ...value,
                password: "",
                hasPassword: false,
                clearPassword: true,
                copyFromAccountId: "",
              })
            }
          >
            {t("networkProxy.accountClearPassword")}
          </Button>
        )}
      </div>

      {showFields && (
        <div className="network-proxy-fields">
          <Label className="pcm-field">
            <span className="pcm-label">
              {t("networkProxy.accountUsername")}
            </span>
            <Input
              value={value.username ?? ""}
              disabled={disabled}
              autoComplete="off"
              spellCheck={false}
              maxLength={256}
              placeholder={t("networkProxy.accountUsernamePlaceholder")}
              onChange={(e) =>
                onChange({
                  ...value,
                  username: e.target.value,
                  copyFromAccountId: "",
                })
              }
            />
          </Label>
          <div className="pcm-field">
            <Label className="pcm-label">
              {t("networkProxy.accountPassword")}
            </Label>
            <PasswordInput
              value={value.password ?? ""}
              disabled={disabled}
              ariaLabel={t("networkProxy.accountPassword")}
              badgeText={
                hasSavedPwd && !value.password
                  ? t("networkProxy.accountPasswordSavedPill")
                  : undefined
              }
              placeholder={t(
                hasSavedPwd
                  ? "networkProxy.accountPasswordSavedPlaceholder"
                  : "networkProxy.accountPasswordPlaceholder",
              )}
              onChange={(password) =>
                onChange({
                  ...value,
                  password,
                  clearPassword: false,
                  copyFromAccountId: "",
                })
              }
            />
          </div>
        </div>
      )}

      {value.clearPassword && !value.password && (
        <p className="text-xs text-muted">
          {t("networkProxy.accountPasswordClearedHint")}
        </p>
      )}
      {missingUser && (
        <div role="alert" className="network-proxy-feedback" data-tone="error">
          {t("networkProxy.accountUserRequiredForPass")}
        </div>
      )}
    </div>
  );
}
