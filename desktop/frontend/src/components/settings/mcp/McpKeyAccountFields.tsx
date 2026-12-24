import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import { McpAccountGrid } from "./McpAccountGrid";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { SwitchRow } from "../SwitchRow";
import type { McpKeyFormState } from "./McpKeyModal";
import { workspaceScopes } from "./mcpPermissions";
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
  const { t } = useI18n();
  const [search, setSearch] = useState("");
  const viewport = useRef<HTMLDivElement>(null);
  const query = search.trim().toLowerCase();
  const shown = accounts.filter(
    ({ name, email }) =>
      !query ||
      email.toLowerCase().includes(query) ||
      name.toLowerCase().includes(query),
  );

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
          {!form.allAccounts && (
            <span
              className={
                selected.length ? "mcp-tag is-accent" : "mcp-tag is-neutral"
              }
              aria-live="polite"
            >
              {t("mcp.accountScopeCount", { count: selected.length })}
            </span>
          )}
        </header>

        <div
          className={`mcp-scope-all-card${form.allAccounts ? " is-active" : ""}`}
        >
          <SwitchRow
            heading={t("mcp.allAccountsExplicit")}
            desc={form.allAccounts ? undefined : t("mcp.pickAccountHint")}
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
                        (scope) => !workspaceScopes.includes(scope),
                      ),
                    }),
              });
            }}
          />
        </div>

        {!form.allAccounts && accounts.length >= 8 && (
          <Label className="mcp-scope-search">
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
          <McpAccountGrid
            accounts={shown}
            selected={selected}
            disabled={submitting}
            onChange={(selectedAccounts) => onPatch({ selectedAccounts })}
          />
        </FadeScroll>
      ) : (
        <div className="mcp-key-empty text-xs text-muted">
          {t(query ? "mcp.accountSearchEmpty" : "mcp.accountPickerEmpty")}
        </div>
      )}
    </section>
  );
}
