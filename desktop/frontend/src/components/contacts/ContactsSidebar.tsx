import { ProfileSwitcherCard } from "../shell/ProfileSwitcherCard";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ContactsCompactRail } from "./ContactsCompactRail";
import {
  useContactGroups,
  useContactViews,
  type ContactNavFilter,
} from "./contactViews";

export function ContactsSidebar({
  collapsed,
  navFilter,
  groupFilter,
  accountFilter,
  onSelectNav,
  onSelectGroup,
  onSelectAccount,
}: {
  collapsed: boolean;
  navFilter: ContactNavFilter;
  groupFilter: string | null;
  accountFilter: string | null;
  onSelectNav: (nav: ContactNavFilter) => void;
  onSelectGroup: (group: string | null) => void;
  onSelectAccount: (accId: string | null) => void;
}) {
  const { viewport, workspace } = useApp();
  const { t, localizeGroup, localizeText } = useI18n();

  const navItems = useContactViews();
  const groups = useContactGroups();

  if (collapsed || viewport === "compact") {
    return (
      <ContactsCompactRail
        navItems={navItems}
        navFilter={navFilter}
        groupFilter={groupFilter}
        onSelectNav={onSelectNav}
        onSelectGroup={onSelectGroup}
      />
    );
  }

  return (
    <aside
      className="panel-card sidebar-pane"
      aria-label={t("contacts.sidebarAria")}
    >
      <div className="sidebar-core-fixed">
        <Button
          variant="plain"
          className="compose-cta"
          onClick={() =>
            workspace.setOverlay({
              type: "contact-edit",
              group: groupFilter ?? undefined,
            })
          }
        >
          <Icon name="plus" size={15} />
          <span>{t("contacts.newContact")}</span>
        </Button>

        <Button
          variant="plain"
          className="nav-item"
          onClick={() => workspace.setScreen("mail")}
        >
          <span className="nav-item-main">
            <Icon name="arrowLeft" size={14} />
            <span className="nav-item-label">{t("contacts.backToInbox")}</span>
          </span>
        </Button>

        <div className="sidebar-section-head">
          <span>{t("contacts.viewsSection")}</span>
        </div>
        <div className="nav-section">
          {navItems.map(([id, label, count, icon]) => (
            <Button
              variant="plain"
              key={id}
              data-nav-current={navFilter === id && !groupFilter}
              className={`nav-item${navFilter === id && !groupFilter ? " active" : ""}`}
              onClick={() => {
                onSelectNav(id);
                onSelectGroup(null);
              }}
            >
              <span className="nav-item-main">
                <Icon name={icon} size={14} />
                <span className="nav-item-label">{label}</span>
              </span>
              <span className="nav-count">{count}</span>
            </Button>
          ))}
        </div>

        <div className="sidebar-divider" />
      </div>

      <FadeScroll
        className="sidebar-scroll"
        label={t("contacts.groupsScrollLabel")}
      >
        <div className="nav-section">
          <div className="sidebar-section-head">
            <span>{t("contacts.groupsSection")}</span>
            <Button
              variant="plain"
              className="nav-section-action"
              aria-label={t("contacts.manageGroups")}
              onClick={() =>
                workspace.setOverlay({
                  type: "contact-groups",
                  group: groupFilter ?? undefined,
                })
              }
            >
              {t("contacts.manageShort")}
            </Button>
          </div>
          {groups.map(({ name: g, count }) => (
            <Button
              variant="plain"
              key={g}
              data-nav-current={groupFilter === g}
              className={`nav-item${groupFilter === g ? " active" : ""}`}
              onClick={() => {
                onSelectNav("all");
                onSelectGroup(groupFilter === g ? null : g);
              }}
            >
              <span className="nav-item-main">
                <Icon name="tag" size={13} />
                <span className="nav-item-label">{localizeGroup(g)}</span>
              </span>
              <span className="nav-count">{count}</span>
            </Button>
          ))}
        </div>

        <div className="nav-section">
          <div className="sidebar-section-head">
            <span>{t("contacts.byAccountSection")}</span>
          </div>
          {workspace.accounts.map((acc) => (
            <Button
              variant="plain"
              key={acc.id}
              aria-pressed={accountFilter === acc.id}
              className="nav-item contact-account-filter"
              onClick={() =>
                onSelectAccount(accountFilter === acc.id ? null : acc.id)
              }
            >
              <span className="nav-item-main">
                <ProviderIcon provider={acc.provider} size={16} />
                <span className="nav-item-label">
                  {localizeText(acc.shortTag)}
                </span>
              </span>
            </Button>
          ))}
        </div>
      </FadeScroll>
      <div className="sidebar-footer">
        <ProfileSwitcherCard />
      </div>
    </aside>
  );
}
