import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useEffect, useId, useRef } from "react";
import { useI18n } from "../../i18n";
import {
  parsePastedProxyEndpoint,
  type AccountProxy,
  type AccountProxyMode as Mode,
} from "../../services/accountProxyApi";
import { CustomSelect } from "../common/CustomSelect";
import { AccountProxyAuthFields } from "./AccountProxyAuthFields";
import { AccountProxyCopyPicker } from "./AccountProxyCopyPicker";
import { AccountProxyMode } from "./AccountProxyMode";

function dropCopyRef(next: AccountProxy): AccountProxy {
  if (!next.copyFromAccountId) return next;
  const copy = { ...next };
  delete copy.copyFromAccountId;
  return copy;
}

export function AccountProxyFields({
  value,
  excludeAccountId,
  inSettings,
  onChange,
  disabled,
}: {
  value: AccountProxy;
  excludeAccountId?: string;
  inSettings?: boolean;
  onChange: (next: AccountProxy) => void;
  disabled?: boolean;
}) {
  const { t } = useI18n();
  const hintId = useId();
  const mode: Mode =
    value.mode === "custom" || value.mode === "off" ? value.mode : "inherit";
  const customStash = useRef<AccountProxy>({
    mode: "custom",
    protocol: value.protocol || "http",
    address: value.address || "",
    username: value.username,
    password: value.password,
    hasPassword: value.hasPassword,
    clearPassword: value.clearPassword,
    copyFromAccountId: value.copyFromAccountId,
  });

  useEffect(() => {
    if (mode === "custom") {
      customStash.current = { ...value, protocol: value.protocol || "http" };
    }
  }, [mode, value]);

  const handleModeChange = (nextMode: Mode) => {
    if (nextMode === "custom") {
      onChange({
        ...customStash.current,
        mode: "custom",
        protocol: customStash.current.protocol || "http",
      });
      return;
    }
    onChange({ mode: nextMode, protocol: "", address: "" });
  };

  const handleAddressInput = (raw: string) => {
    const parsed = parsePastedProxyEndpoint(raw, value.protocol || "http");
    if (parsed) {
      onChange(dropCopyRef({ ...value, ...parsed }));
      return;
    }
    onChange(dropCopyRef({ ...value, address: raw }));
  };

  const custom = mode === "custom";
  const proto = value.protocol || "http";

  return (
    <div className="account-proxy-body">
      <AccountProxyMode
        inSettings={inSettings}
        value={mode}
        disabled={disabled}
        onChange={handleModeChange}
      />

      {!custom && (
        <p className="text-xs text-muted">
          {t(
            mode === "off"
              ? "networkProxy.accountOffHint"
              : "networkProxy.accountInheritHint",
          )}
        </p>
      )}

      {custom && (
        <div className="col gap-8">
          <AccountProxyCopyPicker
            excludeAccountId={excludeAccountId}
            selectedId={value.copyFromAccountId}
            disabled={disabled}
            onSelect={onChange}
          />

          <div className="network-proxy-fields">
            <div className="pcm-field">
              <span className="pcm-label">{t("networkProxy.protocol")}</span>
              <CustomSelect
                fullWidth
                ariaLabel={t("networkProxy.protocol")}
                value={proto}
                options={[
                  { value: "http", label: "HTTP CONNECT" },
                  { value: "https", label: "HTTPS Proxy" },
                  { value: "socks5", label: "SOCKS5" },
                ]}
                disabled={disabled}
                onChange={(protocol) =>
                  onChange(dropCopyRef({ ...value, protocol }))
                }
              />
            </div>
            <Label className="pcm-field">
              <span className="pcm-label">{t("networkProxy.address")}</span>
              <Input
                value={value.address}
                onChange={(e) => handleAddressInput(e.target.value)}
                aria-describedby={hintId}
                autoComplete="off"
                spellCheck={false}
                placeholder={
                  proto === "socks5"
                    ? "127.0.0.1:1080"
                    : proto === "https"
                      ? "proxy.example.com:443"
                      : "127.0.0.1:7890"
                }
                maxLength={512}
                disabled={disabled}
              />
            </Label>
          </div>

          <AccountProxyAuthFields
            value={value}
            disabled={disabled}
            onChange={onChange}
          />

          <p className="text-xs text-muted" id={hintId}>
            {t("networkProxy.accountCustomHint")}
          </p>
        </div>
      )}
    </div>
  );
}
