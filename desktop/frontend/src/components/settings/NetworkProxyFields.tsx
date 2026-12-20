import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import type { ProxySettings } from "../../types/settings";
import { CustomSelect } from "../common/CustomSelect";

export function NetworkProxyFields({
  draft,
  disabled,
  edit,
}: {
  draft: ProxySettings;
  disabled: boolean;
  edit: (patch: Partial<ProxySettings>) => void;
}) {
  const { t } = useI18n();
  const custom = draft.proxyMode === "custom";
  return (
    <div
      className="network-proxy-expand"
      data-open={custom}
      inert={!custom}
      aria-hidden={!custom}
    >
      <div>
        <div className="network-proxy-fields">
          <div className="pcm-field">
            {t("networkProxy.protocol")}
            <CustomSelect
              fullWidth
              ariaLabel={t("networkProxy.protocol")}
              value={draft.proxyProtocol}
              disabled={disabled || !custom}
              options={[
                { value: "http", label: "HTTP CONNECT" },
                { value: "socks5", label: "SOCKS5" },
              ]}
              onChange={(value) =>
                edit({
                  proxyProtocol: value === "socks5" ? "socks5" : "http",
                })
              }
            />
          </div>
          <Label className="pcm-field">
            {t("networkProxy.address")}
            <Input
              value={draft.proxyAddress}
              disabled={disabled || !custom}
              spellCheck={false}
              autoComplete="off"
              maxLength={512}
              placeholder={
                draft.proxyProtocol === "socks5"
                  ? "socks5://127.0.0.1:1080"
                  : "127.0.0.1:7890"
              }
              onChange={(e) => edit({ proxyAddress: e.target.value })}
            />
          </Label>
        </div>
        <p className="text-xs text-muted">{t("networkProxy.customHint")}</p>
      </div>
    </div>
  );
}
