import { useI18n } from "../../i18n";
import {
  accountProxyApi,
  type AccountProxy,
} from "../../services/accountProxyApi";
import { useApp } from "../../state/AppContext";
import { CustomSelect } from "../common/CustomSelect";

function useSafeAccounts() {
  try {
    return useApp().workspace?.accounts ?? [];
  } catch {
    return [];
  }
}

export function AccountProxyCopyPicker({
  excludeAccountId,
  selectedId,
  disabled,
  onSelect,
}: {
  excludeAccountId?: string;
  selectedId?: string;
  disabled?: boolean;
  onSelect: (next: AccountProxy) => void;
}) {
  const { t } = useI18n();
  const peers = useSafeAccounts().filter(
    (a) =>
      a.id !== excludeAccountId &&
      a.proxyMode === "custom" &&
      Boolean(a.proxyAddress),
  );
  if (peers.length === 0) return null;

  const handleCopy = async (srcId: string) => {
    if (!srcId) return;
    const peer = peers.find((a) => a.id === srcId);
    if (!accountProxyApi.enabled()) {
      if (peer) {
        onSelect({
          mode: "custom",
          protocol: peer.proxyProtocol || "http",
          address: peer.proxyAddress || "",
          copyFromAccountId: srcId,
        });
      }
      return;
    }
    const loaded = await accountProxyApi.get(srcId).catch(() => null);
    if (!loaded) return;
    onSelect({
      ...loaded,
      mode: "custom",
      password: "",
      clearPassword: false,
      copyFromAccountId: loaded.hasPassword ? srcId : undefined,
    });
  };

  return (
    <div className="pcm-field">
      <span className="pcm-label">{t("networkProxy.accountCopyLabel")}</span>
      <CustomSelect
        fullWidth
        showSublabelInTrigger
        ariaLabel={t("networkProxy.accountCopyLabel")}
        value={selectedId ?? ""}
        disabled={disabled}
        options={[
          { value: "", label: t("networkProxy.accountCopyPlaceholder") },
          ...peers.map((a) => ({
            value: a.id,
            label: a.name || a.email,
            sublabel: `${a.email} · ${(a.proxyProtocol ?? "http").toUpperCase()} ${a.proxyAddress ?? ""}`,
          })),
        ]}
        onChange={(id) => void handleCopy(id)}
      />
    </div>
  );
}
