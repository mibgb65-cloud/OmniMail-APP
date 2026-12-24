import { useI18n } from "../../../i18n";
import type { McpScope } from "../../../types/mcp";
import { SwitchRow } from "../SwitchRow";
import type { McpKeyFormState } from "./McpKeyModal";
import { McpKeySection } from "./McpKeySection";
import { scopeLabels, updateScope, workspaceScopes } from "./mcpPermissions";
import {
  catalogFor,
  grantedTools,
  groupTools,
  type Access,
} from "./catalog/permissions";
import { usePermissionCatalog } from "./catalog/PermissionCatalog";
import { EndpointList } from "./catalog/EndpointList";
import { scopeTitle } from "./catalog/endpointText";
import "./mcpPermissionFields.css";

export function McpPermissionFields({
  form,
  submitting,
  onPatch,
}: {
  form: McpKeyFormState;
  submitting: boolean;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t } = useI18n();
  const isMcp = form.transport === "mcp";
  const catalog = usePermissionCatalog();
  const access: Access = {
    transport: form.transport,
    scopes: form.scopes,
    allAccounts: form.allAccounts,
    sendPolicy: form.policy === "direct_controlled" ? form.policy : "approval",
    hourlySendLimit: Number(form.hourlyLimit),
  };
  const tools = grantedTools(catalog, access);
  const groups = groupTools(catalogFor(catalog, form.transport));
  const scopes = (Object.keys(scopeLabels) as McpScope[]).filter((scope) => {
    if (!isMcp) return scope === "read_meta" || scope === "read_body";
    return form.allAccounts || !workspaceScopes.includes(scope);
  });
  const toggleScope = (scope: McpScope, checked: boolean) => {
    onPatch({
      scopes: updateScope(form.scopes, scope, checked),
      ...(scope === "read_body" && !checked ? { allowOtp: false } : {}),
    });
  };
  const sendEnabled = isMcp && form.scopes.includes("send_mail");
  const keepDirect = sendEnabled && form.policy === "direct_controlled";
  const otpOption = isMcp && form.scopes.includes("read_body");

  return (
    <McpKeySection
      title={t("mcp.authModeLabel")}
      description={isMcp ? t("mcp.permissionHelp") : undefined}
      detail={
        <span className="access-totals" aria-live="polite">
          {t("access.scopeCount", { count: form.scopes.length })}
          {catalog.length > 0 && (
            <> · {t("access.toolCount", { count: tools.length })}</>
          )}
        </span>
      }
    >
      <div className="mcp-perm-list">
        {scopes.map((scope) => {
          const enabled = form.scopes.includes(scope);
          const group = groups.find((item) => item.scope === scope);
          const heading =
            scope === "send_mail" && form.policy !== "direct_controlled"
              ? scopeLabels.send_mail
              : scopeTitle(scope, form.transport, access);
          return (
            <div
              key={scope}
              className={`mcp-perm-item${enabled ? " is-enabled" : ""}`}
            >
              <SwitchRow
                heading={t(heading)}
                checked={enabled}
                disabled={submitting}
                onChange={(checked) => toggleScope(scope, checked)}
              />
              {group && (
                <details className="access-disclosure">
                  <summary
                    aria-label={[t(heading), t("access.details")].join(" · ")}
                  >
                    <code>{scope}</code>
                  </summary>
                  <EndpointList
                    group={group}
                    audience={form.transport}
                    access={access}
                  />
                </details>
              )}
            </div>
          );
        })}
      </div>

      {isMcp && !form.allAccounts && (
        <span className="text-xs text-muted">
          {t("mcp.workspaceScopeHint")}
        </span>
      )}
      {(sendEnabled || otpOption) && (
        <div className="mcp-perm-extras">
          {keepDirect ? (
            <div className="mcp-perm-extra-card">
              <SwitchRow
                heading={t("mcp.keepLegacyDirect")}
                desc={t("access.directDetail", { limit: form.hourlyLimit })}
                checked
                disabled={submitting}
                onChange={() => onPatch({ policy: "approval" })}
              />
            </div>
          ) : (
            sendEnabled && (
              <p className="mcp-perm-callout is-warn text-xs">
                <span>{t("mcp.sendRequiresApproval")}</span>
              </p>
            )
          )}
          {otpOption && (
            <div
              className={`mcp-perm-extra-card${form.allowOtp ? " is-caution" : ""}`}
            >
              <SwitchRow
                heading={t("mcp.otpPlaintextTitle")}
                desc={t("mcp.otpPlaintextWarn")}
                checked={form.allowOtp}
                disabled={submitting}
                onChange={(allowOtp) => onPatch({ allowOtp })}
              />
            </div>
          )}
        </div>
      )}
    </McpKeySection>
  );
}
