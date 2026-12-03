import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { McpScope } from "../../../types/mcp";
import { Checkbox } from "../../common/Checkbox";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import type { McpKeyFormState } from "./McpKeyModal";

type KeyAccount = Pick<EmailAccount, "id" | "name" | "email" | "provider">;

export function isEligibleMcpAccount(account: KeyAccount) {
  const provider = account.provider.trim().toLowerCase();
  return (
    provider !== "muse" &&
    provider !== "musemail" &&
    !account.email.toLowerCase().endsWith("@muse.ai")
  );
}

export function McpPermissionFields({
  form,
  accounts,
  onPatch,
}: {
  form: McpKeyFormState;
  accounts: KeyAccount[];
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t } = useI18n();
  const isMcp = form.transport === "mcp";
  const scopes: Array<[McpScope, string]> = [
    ["read_meta", t("mcp.permMetadata")],
    ["read_body", t("mcp.permBody")],
  ];
  if (isMcp) {
    scopes.push(
      ["read_folders", t("mcp.permFolders")],
      ["write_draft", t("mcp.permDraft")],
      ["send_mail", t("mcp.permSend")],
    );
    if (form.allAccounts) scopes.push(["read_contacts", t("mcp.permContacts")]);
  }
  const toggleScope = (scope: McpScope, checked: boolean) => {
    onPatch({
      scopes: checked
        ? [...form.scopes, scope]
        : form.scopes.filter((item) => item !== scope),
      ...(scope === "read_body" && !checked ? { allowOtp: false } : {}),
    });
  };
  return (
    <>
      <div
        className="mcp-field"
        role="group"
        aria-label={t("mcp.allowedAccountsLabel")}
      >
        <span className="mcp-field-label">{t("mcp.allowedAccountsLabel")}</span>
        <Checkbox
          checked={form.allAccounts}
          ariaLabel={t("mcp.allAccountsExplicit")}
          onChange={(allAccounts) =>
            onPatch({
              allAccounts,
              ...(allAccounts
                ? { selectedAccounts: [] }
                : {
                    scopes: form.scopes.filter(
                      (scope) => scope !== "read_contacts",
                    ),
                  }),
            })
          }
        >
          {t("mcp.allAccountsExplicit")}
        </Checkbox>
        <span className="mcp-footer-hint">
          {t(
            form.allAccounts
              ? "mcp.allAccountsIncludesFuture"
              : "mcp.pickAccountHint",
          )}
        </span>
        {!form.allAccounts && accounts.length > 0 && (
          <FadeScroll
            className="mcp-accounts-scroll"
            surface="--bg-surface"
            label={t("mcp.allowedAccountsLabel")}
          >
            <div className="mcp-accounts-grid">
              {accounts.map(({ id, email }) => {
                const checked = form.selectedAccounts.includes(id);
                return (
                  <div
                    className={`mcp-account-cell ${checked ? "is-checked" : ""}`}
                    key={id}
                  >
                    <Checkbox
                      checked={checked}
                      ariaLabel={email}
                      size="sm"
                      onChange={(on) =>
                        onPatch({
                          selectedAccounts: on
                            ? [...form.selectedAccounts, id]
                            : form.selectedAccounts.filter(
                                (value) => value !== id,
                              ),
                        })
                      }
                    >
                      <code className="mcp-account-email">{email}</code>
                    </Checkbox>
                  </div>
                );
              })}
            </div>
          </FadeScroll>
        )}
      </div>
      <div
        className="mcp-field"
        role="group"
        aria-label={t("mcp.authModeLabel")}
      >
        <span className="mcp-field-label">{t("mcp.authModeLabel")}</span>
        {scopes.map(([scope, title]) => (
          <Checkbox
            key={scope}
            ariaLabel={title}
            checked={form.scopes.includes(scope)}
            onChange={(checked) => toggleScope(scope, checked)}
          >
            {title}
          </Checkbox>
        ))}
        {isMcp &&
          form.scopes.includes("send_mail") &&
          (form.policy === "direct_controlled" ? (
            <Checkbox
              checked
              ariaLabel={t("mcp.keepLegacyDirect")}
              onChange={() => onPatch({ policy: "approval" })}
            >
              {t("mcp.keepLegacyDirect")}
            </Checkbox>
          ) : (
            <span className="mcp-footer-hint">
              {t("mcp.sendRequiresApproval")}
            </span>
          ))}
        {isMcp && form.scopes.includes("read_body") && (
          <Checkbox
            checked={form.allowOtp}
            ariaLabel={t("mcp.otpPlaintextTitle")}
            onChange={(allowOtp) => onPatch({ allowOtp })}
          >
            {t("mcp.otpPlaintextTitle")}
          </Checkbox>
        )}
      </div>
    </>
  );
}
