import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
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
    <section
      className="mcp-scope-pane"
      aria-label={t("mcp.accountSectionTitle")}
    >
      <div className="mcp-scope-top">
        <header className="mcp-key-section-head">
          <div className="mcp-key-section-label">
            <h3>{t("mcp.accountSectionTitle")}</h3>
          </div>
          <span
            className={`mcp-tag ${form.allAccounts || selected.length ? "is-accent" : "is-neutral"}`}
            aria-live="polite"
          >
            {form.allAccounts
              ? t("mcp.accountScopeAll")
              : t("mcp.accountScopeCount", { count: selected.length })}
          </span>
        </header>

        <div
          className={`mcp-scope-all-card${form.allAccounts ? " is-active" : ""}`}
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
                        (scope) =>
                          ![
                            "read_contacts",
                            "read_knowledge",
                            "read_business",
                          ].includes(scope),
                      ),
                    }),
              });
            }}
          />
        </div>

        {!form.allAccounts && accounts.length >= 8 && (
          <Label className="mcp-scope-search">
            <Icon name="search" size={14} className="mcp-scope-search-icon" />
            <Input
              type="search"

              aria-label={t("mcp.accountSearch")}
              placeholder={t("mcp.accountSearch")}
              maxLength={256}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                if (viewport.current) viewport.current.scrollTop = 0;
              }}
            />
          </Label>
        )}
      </div>

      {form.allAccounts ? (
        <div className="mcp-scope-all-state">
          <span className="mcp-scope-all-icon" aria-hidden="true">
            <Icon name="checkCircle" size={20} />
          </span>
          <strong className="mcp-scope-all-title">
            {t("mcp.summaryAllAccounts", { count: accounts.length })}
          </strong>
          <p className="text-xs text-muted">
            {t("mcp.allAccountsIncludesFuture")}
          </p>
        </div>
      ) : shown.length ? (
        <FadeScroll
          className="mcp-accounts-scroll"
          surface="--bg-surface"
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
                        <ProviderIcon provider={provider} size={20} bare />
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
        <div className="mcp-key-empty text-xs text-muted">
          {t(query ? "mcp.accountSearchEmpty" : "mcp.accountPickerEmpty")}
        </div>
      )}
    </section>
  );
}
