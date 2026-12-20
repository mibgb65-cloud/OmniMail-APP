import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { JmapConnectionFields } from "../common/jmap/JmapConnectionFields";
import type { JmapConnection } from "../common/jmap/jmapConnection";
import { AccountDisplayNameField } from "./AccountNamingWidgets";
import { AccountProxyCollapsible } from "./AccountProxyCollapsible";
import type { ProviderGuideFormProps } from "./ProviderGuideForm";
import { needsProxyAction, ProxyProbeActions } from "./ProxyProbeActions";

export function JmapGuideForm(
  p: Pick<
    ProviderGuideFormProps,
    | "provider"
    | "meta"
    | "email"
    | "accountName"
    | "secret"
    | "proxy"
    | "proxyOpenSignal"
    | "status"
    | "report"
    | "onEmailChange"
    | "onAccountNameChange"
    | "onSecretChange"
    | "onProxyChange"
    | "onStepLabelChange"
    | "onConfigureProxy"
  > & {
    connection: JmapConnection;
    onConnectionChange: (value: JmapConnection) => void;
  },
) {
  const { t } = useI18n();
  return (
    <div className="pcm-form-col">
      <Label className="pcm-field">
        <span className="pcm-label">{t("onboarding.emailAddressLabel")}</span>
        <Input
          type="email"

          autoComplete="email"
          maxLength={254}
          value={p.email}
          placeholder={p.meta.emailPlaceholder}
          onChange={(e) => p.onEmailChange(e.target.value)}
        />
      </Label>
      <AccountDisplayNameField
        provider={p.provider}
        email={p.email}
        value={p.accountName}
        onChange={p.onAccountNameChange}
      />
      <JmapConnectionFields
        fastmail={p.provider === "fastmail"}
        value={p.connection}
        secret={p.secret}
        onChange={p.onConnectionChange}
        onSecretChange={p.onSecretChange}
      />
      <AccountProxyCollapsible
        value={p.proxy}
        openSignal={p.proxyOpenSignal}
        disabled={p.status === "loading"}
        onChange={p.onProxyChange}
      />
      <HandshakeSteps
        protocol="jmap"
        running={p.status === "loading"}
        report={p.report}
        onStepLabelChange={p.onStepLabelChange}
      />
      {p.status !== "loading" && needsProxyAction(p.report) && (
        <ProxyProbeActions onConfigure={p.onConfigureProxy} />
      )}
    </div>
  );
}
