import { Button } from "../ui/button";
import { Skeleton } from "../ui/skeleton";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { FolderRulesButton } from "../folders/FolderSection";

export function SidebarAccountSkeleton() {
  return (
    <div className="nav-section-list" aria-hidden="true">
      {[82, 68, 76].map((w, idx) => (
        <div
          key={idx}
          className="row"
          style={{ height: 30, padding: "0 8px", gap: 8 }}
        >
          <Skeleton
            style={{ width: 16, height: 16, borderRadius: 4, flexShrink: 0 }}
          />
          <Skeleton style={{ width: `${w}%`, height: 12, borderRadius: 4 }} />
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
  showRules,
  onToggleCollapsed,
  onAddAccount,
}: {
  listId: string;
  accountCount: number;
  accountsHydrated?: boolean;
  collapsed: boolean;
  hasIssueAccount: boolean;
  showRules: boolean;
  onToggleCollapsed: () => void;
  onAddAccount: () => void;
}) {
  const { t } = useI18n();
  const hasAccounts = accountCount > 0;
  const effectiveCollapsed = hasAccounts && collapsed;
  const toggleLabel = t(
    effectiveCollapsed
      ? "sidebar.expandAccountsAria"
      : "sidebar.collapseAccountsAria",
  );

  return (
    <div className="nav-section-head account-section-head">
      {hasAccounts ? (
        <Button
          variant="plain"
          className="nav-section-toggle"
          aria-expanded={!effectiveCollapsed}
          aria-controls={listId}
          aria-label={toggleLabel}
          title={toggleLabel}
          onClick={onToggleCollapsed}
        >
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
        </Button>
      ) : (
        <span className="truncate">
          {t("sidebar.accounts")}
          {accountsHydrated ? ` (${accountCount})` : ""}
        </span>
      )}

      {showRules && <FolderRulesButton />}
      <Button
        variant="plain"
        className="nav-section-action"
        aria-label={t("onboarding.addAccountHeading")}
        title={t("onboarding.addAccountHeading")}
        onClick={onAddAccount}
      >
        <Icon name="plus" size={13} /> <span>{t("sidebar.addAccountBtn")}</span>
      </Button>
    </div>
  );
}
