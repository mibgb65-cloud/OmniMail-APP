import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Checkbox } from "../../common/Checkbox";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { SwitchRow } from "../SwitchRow";
import type { McpKeyFormState } from "./McpKeyModal";
import { McpKeySection } from "./McpKeySection";
import "./mcpKeyAccountPicker.css";

export type McpKeyAccount = Pick<
  EmailAccount,
  "id" | "name" | "email" | "provider"
>;

export function isEligibleMcpAccount(account: McpKeyAccount) {
  const provider = account.provider.trim().toLowerCase();
  return (
    provider !== "muse" &&
    provider !== "musemail" &&
    !account.email.toLowerCase().endsWith("@muse.ai")
  );
}

export function McpKeyAccountFields({
  form,
  accounts,
  selected,
  submitting,
  onPatch,
}: {
  form: McpKeyFormState;
  accounts: McpKeyAccount[];
  selected: string[];
  submitting: boolean;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t, lang } = useI18n();
  const [search, setSearch] = useState("");
  const viewport = useRef<HTMLDivElement>(null);
  const query = search.trim().toLowerCase();
  const shown = accounts.filter(
    ({ name, email }) =>
      !query ||
      email.toLowerCase().includes(query) ||
      name.toLowerCase().includes(query),
  );
  const selectedIds = new Set(selected);
  return (
    <McpKeySection
      icon="mail"
      title={t("mcp.accountSectionTitle")}
      detail={
        <span
          className={`mcp-tag ${form.allAccounts || selected.length ? "is-accent" : "is-neutral"}`}
          aria-live="polite"
        >
          {form.allAccounts
            ? t("mcp.accountScopeAll")
            : t("mcp.accountScopeCount", { count: selected.length })}
        </span>
      }
    >
      <SwitchRow
        heading={t("mcp.allAccountsExplicit")}
        desc={t(
          form.allAccounts
            ? "mcp.allAccountsIncludesFuture"
            : "mcp.pickAccountHint",
        )}
        checked={form.allAccounts}
        disabled={submitting}
        onChange={(allAccounts) => {
          setSearch("");
          onPatch({
            allAccounts,
            ...(allAccounts
              ? { selectedAccounts: [] }
              : {
                  scopes: form.scopes.filter(
                    (scope) => scope !== "read_contacts",
                  ),
                }),
          });
        }}
      />
      {!form.allAccounts && (
        <div className="mcp-key-account-picker">
          {accounts.length >= 8 && (
            <label className="mcp-key-account-search">
              <Icon name="search" size={15} />
              <input
                type="search"
                className="input"
                aria-label={t("mcp.accountSearch")}
                placeholder={t("mcp.accountSearch")}
                maxLength={256}
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  if (viewport.current) viewport.current.scrollTop = 0;
                }}
              />
            </label>
          )}
          {shown.length ? (
            <FadeScroll
              className="mcp-accounts-scroll"
              surface="--bg-card"
              label={t("mcp.allowedAccountsLabel")}
              viewportProps={{ ref: viewport }}
            >
              <div className="mcp-accounts-grid">
                {shown.map((account) => {
                  const { id, email, provider } = account;
                  const checked = selectedIds.has(id);
                  const title = resolveSidebarAccountTitle(account, lang);
                  return (
                    <div
                      key={id}
                      className={`mcp-account-cell${checked ? " is-checked" : ""}`}
                    >
                      <Checkbox
                        ariaLabel={email}
                        checked={checked}
                        disabled={submitting}
                        size="sm"
                        onChange={(on) =>
                          onPatch({
                            selectedAccounts: on
                              ? [...selected, id]
                              : selected.filter((value) => value !== id),
                          })
                        }
                      >
                        <span className="mcp-account-label" title={email}>
                          <span className="mcp-account-icon" aria-hidden="true">
                            <ProviderIcon provider={provider} size={21} bare />
                          </span>
                          <span className="mcp-account-text">
                            {title !== email && (
                              <strong className="truncate">{title}</strong>
                            )}
                            <span className="truncate mcp-account-email">
                              {email}
                            </span>
                          </span>
                        </span>
                      </Checkbox>
                    </div>
                  );
                })}
              </div>
            </FadeScroll>
          ) : (
            <p className="mcp-key-empty text-xs text-muted">
              {t(query ? "mcp.accountSearchEmpty" : "mcp.accountPickerEmpty")}
            </p>
          )}
        </div>
      )}
    </McpKeySection>
  );
}
