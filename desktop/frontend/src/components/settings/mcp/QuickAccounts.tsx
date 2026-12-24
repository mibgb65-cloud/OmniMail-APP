import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { Switch } from "../../ui/switch";
import { McpAccountGrid } from "./McpAccountGrid";
import type { McpKeyAccount } from "./McpKeyAccountFields";

export function QuickAccounts({
  accounts,
  selected,
  allAccounts,
  locked,
  onSelect,
  onAll,
}: {
  accounts: McpKeyAccount[];
  selected: string[];
  allAccounts: boolean;
  locked: boolean;
  onSelect: (ids: string[]) => void;
  onAll: (value: boolean) => void;
}) {
  const { t } = useI18n();
  const [search, setSearch] = useState("");
  const searchable = accounts.length >= 6;
  const query = searchable ? search.trim().toLowerCase() : "";
  const shown = accounts.filter(
    ({ name, email }) =>
      !query ||
      name.toLowerCase().includes(query) ||
      email.toLowerCase().includes(query),
  );
  const shownIds = new Set(shown.map((account) => account.id));
  const selectedIds = new Set(selected);
  const checked =
    shown.length > 0 && shown.every(({ id }) => selectedIds.has(id));
  const toggleShown = () => {
    onSelect(
      checked
        ? selected.filter((id) => !shownIds.has(id))
        : Array.from(new Set([...selected, ...shownIds])),
    );
  };
  return (
    <section className="quick-accounts" aria-label={t("codexUi.account")}>
      <div className="quick-heading">
        <h3 className="settings-section-title">
          {t("codexUi.account")}
          <span className="access-totals" aria-live="polite">
            {allAccounts
              ? t("mcp.summaryAllAccounts", { count: accounts.length })
              : t("mcp.accountScopeCount", { count: selected.length })}
          </span>
        </h3>
        <Label className="quick-all">
          {t("mcp.allAccountsExplicit")}
          <Switch
            checked={allAccounts}
            disabled={locked || !accounts.length}
            aria-label={t("mcp.allAccountsExplicit")}
            onCheckedChange={onAll}
          />
        </Label>
      </div>
      {allAccounts ? (
        <span className="access-note">
          {t("mcp.allAccountsIncludesFuture")}
        </span>
      ) : (
        accounts.length > 0 && (
          <>
            {accounts.length > 1 && (
              <div className="quick-pick-actions">
                {searchable && (
                  <div className="mcp-scope-search">
                    <Input
                      type="search"
                      aria-label={t("mcp.accountSearch")}
                      placeholder={t("mcp.accountSearch")}
                      value={search}
                      maxLength={256}
                      onChange={(e) => setSearch(e.target.value)}
                    />
                  </div>
                )}
                <Button
                  size="sm"
                  variant="ghost"
                  disabled={locked || !shown.length}
                  onClick={toggleShown}
                >
                  {query
                    ? t(
                        checked
                          ? "access.clearMatches"
                          : "access.selectMatches",
                      )
                    : t(
                        checked
                          ? "access.clearCurrent"
                          : "access.selectCurrent",
                      )}
                </Button>
              </div>
            )}
            {shown.length ? (
              <McpAccountGrid
                accounts={shown}
                selected={selected}
                disabled={locked}
                onChange={onSelect}
              />
            ) : (
              <span className="access-note">{t("mcp.accountSearchEmpty")}</span>
            )}
          </>
        )
      )}
    </section>
  );
}
