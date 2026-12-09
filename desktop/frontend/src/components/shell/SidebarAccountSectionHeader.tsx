import { useI18n } from "../../i18n";
import type { EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { Icon } from "../common/Icon";

export function SidebarAccountSkeleton() {
  return (
    <div className="nav-section-list" aria-hidden="true">
      {[82, 68, 76].map((w, idx) => (
        <div
          key={idx}
          className="row"
          style={{ height: 34, padding: "0 8px", gap: 8 }}
        >
          <span
            className="omni-shimmer-bar"
            style={{ width: 22, height: 22, borderRadius: 7, flexShrink: 0 }}
          />
          <span
            className="omni-shimmer-bar"
            style={{ width: `${w}%`, height: 12, borderRadius: 4 }}
          />
        </div>
      ))}
    </div>
  );
}

export function SidebarAccountSectionHeader({
  listId,
  accountCount,
  accountsHydrated = true,
  collapsed,
  hasIssueAccount,
  activeAccount,
  onToggleCollapsed,
  onAddAccount,
  onClearAccountFilter,
}: {
  listId: string;
  accountCount: number;
  accountsHydrated?: boolean;
  collapsed: boolean;
  hasIssueAccount: boolean;
  activeAccount: EmailAccount | null;
  onToggleCollapsed: () => void;
  onAddAccount: () => void;
  onClearAccountFilter: () => void;
}) {
  const { t, lang } = useI18n();
  const hasAccounts = accountCount > 0;
  const effectiveCollapsed = hasAccounts && collapsed;

  return (
    <>
      <div className="nav-section-head">
        {hasAccounts ? (
          <button
            type="button"
            className="nav-section-toggle"
            aria-expanded={!effectiveCollapsed}
            aria-controls={listId}
            aria-label={t(
              effectiveCollapsed
                ? "sidebar.expandAccountsAria"
                : "sidebar.collapseAccountsAria",
            )}
            onClick={onToggleCollapsed}
          >
            <Icon
              name="chevronRight"
              size={12}
              className={`nav-section-chevron${effectiveCollapsed ? "" : " is-expanded"}`}
            />
            <span className="truncate">
              {t("sidebar.accounts")} ({accountCount})
            </span>
            {effectiveCollapsed && hasIssueAccount && (
              <span
                className="nav-section-issue-dot"
                role="img"
                aria-label={t("sidebar.accountsHasIssueAria")}
                title={t("sidebar.accountsHasIssueAria")}
              />
            )}
          </button>
        ) : (
          <span className="truncate">
            {t("sidebar.accounts")}
            {accountsHydrated ? ` (${accountCount})` : ""}
          </span>
        )}

        <button
          type="button"
          className="nav-section-action"
          onClick={onAddAccount}
        >
          <Icon name="plus" size={12} /> {t("sidebar.addAccountBtn")}
        </button>
      </div>

      {effectiveCollapsed && activeAccount && (
        <div className="sidebar-account-filter-pill">
          <span className="sidebar-account-filter-main">
            <span className="sidebar-account-filter-dot" aria-hidden="true" />
            <span className="truncate">
              {resolveSidebarAccountTitle(activeAccount, lang)}
            </span>
          </span>
          <button
            type="button"
            className="sidebar-account-filter-clear"
            aria-label={t("sidebar.clearAccountFilterAria")}
            title={t("sidebar.clearAccountFilterAria")}
            onClick={onClearAccountFilter}
          >
            <Icon name="x" size={11} />
          </button>
        </div>
      )}
    </>
  );
}
