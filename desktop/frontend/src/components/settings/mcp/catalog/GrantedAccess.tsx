import { useI18n } from "../../../../i18n";
import { useApp } from "../../../../state/AppContext";
import type { McpClientKey } from "../../../../types/mcp";
import { isEligibleMcpAccount } from "../McpKeyAccountFields";
import { usePermissionCatalog } from "./PermissionCatalog";
import { PermissionList } from "./PermissionList";
import { grantedTools } from "./permissions";

export function GrantedAccess({ client }: { client: McpClientKey }) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const catalog = usePermissionCatalog();
  const accounts = workspace.accounts.filter(
    (account) =>
      isEligibleMcpAccount(account) &&
      (client.allAccounts || client.allowedAccountIds.includes(account.id)),
  );
  const missing = client.allAccounts
    ? 0
    : client.allowedAccountIds.length - accounts.length;
  const tools = grantedTools(catalog, client);
  return (
    <details className="access-disclosure access-grant">
      <summary>{t("access.details")}</summary>
      <div className="access-grant-scope">
        <strong>{t("mcp.accountSectionTitle")}</strong>
        <span className="selectable">
          {accounts.map((account) => account.email).join(", ") ||
            t("mcp.accountPickerEmpty")}
        </span>
        {missing > 0 && (
          <span className="access-condition is-missing">
            {t("access.missingAccount", { count: missing })}
          </span>
        )}
      </div>
      {client.transport === "mcp" &&
        client.allowOtpPlaintext &&
        client.scopes.includes("read_body") && (
          <div className="access-note">{t("access.otpDetail")}</div>
        )}
      {catalog.length > 0 ? (
        <PermissionList
          tools={tools}
          audience={client.transport}
          access={client}
        />
      ) : (
        <div className="access-note">{client.scopes.join(", ")}</div>
      )}
    </details>
  );
}
