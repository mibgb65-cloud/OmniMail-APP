import { ProfileSwitcherCard } from "../shell/ProfileSwitcherCard";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import type { ContactNavFilter, ContactView } from "./contactViews";

export function ContactsCompactRail({
  navItems,
  navFilter,
  groupFilter,
  onSelectNav,
  onSelectGroup,
}: {
  navItems: ContactView[];
  navFilter: ContactNavFilter;
  groupFilter: string | null;
  onSelectNav: (nav: ContactNavFilter) => void;
  onSelectGroup: (group: string | null) => void;
}) {
  const { workspace } = useApp();
  const { t, localizeText } = useI18n();

  const ownerName =
    workspace.accounts[0]?.senderName ||
    workspace.accounts[0]?.name ||
    localizeText(
      workspace.activeProfile?.name || t("common.personalWorkspace"),
    );
  const manageAccountsLabel = t("contacts.compactManageAccountsTip", {
    name: ownerName,
  });

  return (
    <aside
      className="panel-card icon-rail-pane"
      aria-label={t("contacts.compactRailAria")}
    >
      <div className="icon-rail-stack">
        <Tooltip
          label={t("contacts.backToInbox")}
          shortcut="G I"
          placement="right"
        >
          <Button
            variant="plain"
            className="icon-rail-btn icon-rail-trigger"
            onClick={() => workspace.setScreen("mail")}
            aria-label={t("contacts.backToInbox")}
          >
            <Icon name="arrowLeft" size={15} />
          </Button>
        </Tooltip>

        <Tooltip label={t("contacts.newContact")} placement="right">
          <Button
            variant="plain"
            className="icon-rail-compose"
            onClick={() =>
              workspace.setOverlay({
                type: "contact-edit",
                group: groupFilter ?? undefined,
              })
            }
            aria-label={t("contacts.newContact")}
          >
            <Icon name="plus" size={15} />
          </Button>
        </Tooltip>

        <div className="icon-rail-divider" />

        {navItems.map(([id, label, count, icon]) => (
          <Tooltip key={id} label={label} badge={count} placement="right">
            <Button
              variant="plain"
              className={`icon-rail-btn ${navFilter === id && !groupFilter ? "active" : ""}`}
              onClick={() => {
                onSelectNav(id);
                onSelectGroup(null);
              }}
              data-nav-current={navFilter === id && !groupFilter}
              aria-label={label}
            >
              <Icon name={icon} size={15} />
            </Button>
          </Tooltip>
        ))}
      </div>

      <div className="icon-rail-stack">
        <Tooltip label={manageAccountsLabel} placement="right">
          <Button
            variant="plain"
            className="icon-rail-btn"
            onClick={() =>
              workspace.setOverlay({ type: "settings", tab: "accounts" })
            }
            aria-label={manageAccountsLabel}
          >
            <Icon name="mail" size={16} />
          </Button>
        </Tooltip>
        <ProfileSwitcherCard rail />
      </div>
    </aside>
  );
}
