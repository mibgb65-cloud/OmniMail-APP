import { useI18n } from "../../../i18n";
import type { McpCreateKeyInput, McpScope } from "../../../types/mcp";
import { Checkbox } from "../../common/Checkbox";
import { Button } from "../../ui/button";
import { scopeTitle } from "./catalog/endpointText";
import { usePermissionCatalog } from "./catalog/PermissionCatalog";
import { PermissionList } from "./catalog/PermissionList";
import { grantedTools, type PermissionGroup } from "./catalog/permissions";

export function QuickScopes({
  input,
  groups,
  locked,
  onScope,
  onOtp,
  onRestore,
}: {
  input: McpCreateKeyInput;
  groups: PermissionGroup[];
  locked: boolean;
  onScope: (scope: McpScope, checked: boolean) => void;
  onOtp: (checked: boolean) => void;
  onRestore: () => void;
}) {
  const { t } = useI18n();
  const catalog = usePermissionCatalog();
  const tools = grantedTools(catalog, input);
  const { scopes, allAccounts } = input;
  if (!catalog.length) return null;
  return (
    <div
      className="quick-scopes"
      role="group"
      aria-label={t("codexUi.permission")}
    >
      <div className="quick-heading">
        <h3 className="settings-section-title">
          {t("codexUi.permission")}
          <span className="access-totals" aria-live="polite">
            {t("access.scopeCount", { count: scopes.length })} ·{" "}
            {t("access.toolCount", { count: tools.length })}
          </span>
        </h3>
        <Button variant="ghost" size="sm" disabled={locked} onClick={onRestore}>
          {t("access.restoreQuick")}
        </Button>
      </div>
      {groups.map(({ scope, tools }) => {
        const restricted =
          !allAccounts && tools.every((tool) => tool.allAccounts);
        const name = t(
          scope === "read_body"
            ? "codexUi.body"
            : scope === "send_mail"
              ? "mcp.permSend"
              : scopeTitle(scope, "mcp"),
        );
        return (
          <Checkbox
            key={scope}
            disabled={locked || restricted}
            checked={scopes.includes(scope)}
            ariaLabel={name}
            onChange={(value) => onScope(scope, value)}
          >
            {name}
          </Checkbox>
        );
      })}
      <Checkbox
        checked={input.allowOtpPlaintext}
        disabled={locked || !scopes.includes("read_body")}
        onChange={onOtp}
        ariaLabel={t("access.quickOtp")}
      >
        {t("access.quickOtp")}
      </Checkbox>
      <span className="access-note">
        {!allAccounts && t("mcp.workspaceScopeHint")} {t("access.quickHelp")}
      </span>
      {input.allowOtpPlaintext && (
        <span className="access-condition is-missing">
          {t("access.otpDetail")}
        </span>
      )}
      <details className="access-disclosure">
        <summary>{t("access.details")}</summary>
        <PermissionList audience="mcp" tools={tools} access={input} />
      </details>
    </div>
  );
}
