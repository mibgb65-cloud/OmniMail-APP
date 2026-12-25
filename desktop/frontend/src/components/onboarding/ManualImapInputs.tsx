import { AccountProxyCollapsible } from "./AccountProxyCollapsible";
import { ManualImapFields } from "./ManualImapFields";
import type { useManualImapController } from "./useManualImapController";

export type ManualController = ReturnType<typeof useManualImapController>;

export function ManualImapInputs({
  controller: c,
  proxyOpenSignal,
}: {
  controller: ManualController;
  proxyOpenSignal?: number;
}) {
  return (
    <>
      <ManualImapFields
        val={c.form}
        effectiveProvider={c.detectedProvider}
        detectedMxHost={c.detectedMx?.[0]}
        detectedProviderLabel={c.detectedMx?.[1]}
        onChange={(patch) => {
          c.setForm((p) => ({ ...p, ...patch }));
          if (c.status === "error") c.setStatus("idle");
        }}
        onDisplayNameChange={(displayName) => {
          c.setUserEditedName(true);
          c.setForm((p) => ({ ...p, displayName }));
          if (c.status === "error") c.setStatus("idle");
        }}
        onEmailBlur={(val) => void c.autoPrefill(val)}
      />

      <AccountProxyCollapsible
        value={c.proxy}
        openSignal={proxyOpenSignal}
        disabled={c.status === "loading"}
        onChange={(next) => {
          c.setProxy(next);
          if (c.status === "error") c.setStatus("idle");
        }}
      />
    </>
  );
}
