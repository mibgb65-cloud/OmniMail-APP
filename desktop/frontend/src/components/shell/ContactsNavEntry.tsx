import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon, type IconName } from "../common/Icon";
import {
  useContactGroups,
  useContactViews,
  type ContactNavFilter,
} from "../contacts/contactViews";
import { Button } from "../ui/button";
import { Separator } from "../ui/separator";
import { useSidebarPopover } from "./useSidebarPopover";

export interface ContactsEntryProps {
  onContactView: (view: ContactNavFilter, group?: string) => void;
}

function ContactMenuItem({
  label,
  count,
  icon,
  onSelect,
}: {
  label: string;
  count: number;
  icon: IconName;
  onSelect: () => void;
}) {
  return (
    <Button
      variant="plain"
      role="menuitem"
      className="nav-item contacts-nav-option"
      onClick={onSelect}
    >
      <span className="nav-item-main">
        <Icon name={icon} size={15} />
        <span className="nav-item-label" title={label}>
          {label}
        </span>
      </span>
      <span className="nav-count">{count}</span>
    </Button>
  );
}

function ContactViewItems({ onContactView }: ContactsEntryProps) {
  const { t, localizeGroup } = useI18n();
  const { workspace } = useApp();
  const views = useContactViews();
  const groups = useContactGroups();
  const renderView = ([view, label, count, icon]: (typeof views)[number]) => (
    <ContactMenuItem
      key={view}
      label={label}
      count={count}
      icon={icon}
      onSelect={() => onContactView(view)}
    />
  );
  return (
    <>
      {views.filter(([view]) => view !== "blacklist").map(renderView)}
      <Separator className="contacts-nav-divider" />
      <div
        className="contacts-nav-groups"
        role="group"
        aria-label={t("contacts.groupsSection")}
      >
        <div className="sidebar-section-head">
          <span>{t("contacts.groupsSection")}</span>
          <Button
            role="menuitem"
            variant="plain"
            className="nav-section-action"
            aria-label={t("contacts.manageGroups")}
            onClick={() => {
              workspace.setLeftNavOpen(false);
              workspace.setOverlay({ type: "contact-groups" });
            }}
          >
            {t("contacts.manageShort")}
          </Button>
        </div>
        {groups.map(({ name, count }) => (
          <ContactMenuItem
            key={name}
            label={localizeGroup(name)}
            count={count}
            icon="tag"
            onSelect={() => onContactView("all", name)}
          />
        ))}
      </div>
      <Separator className="contacts-nav-divider" />
      {views.filter(([view]) => view === "blacklist").map(renderView)}
    </>
  );
}

export function ContactsNavEntry({
  layout = "wide",
  onContactView,
}: ContactsEntryProps & { layout?: "wide" | "drawer" | "rail" }) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const rail = layout === "rail";
  const drawer = layout === "drawer";
  const divider = rail ? "icon-rail-divider" : "sidebar-divider";
  const enabled =
    (!workspace.overlay || workspace.overlay.type === "none") &&
    !workspace.activeProfile?.locked &&
    (drawer ? workspace.leftNavOpen : !workspace.leftNavOpen);
  const {
    id,
    trigger,
    menu,
    geometry,
    close,
    enter,
    leave,
    stop,
    activate,
    onTriggerKeyDown,
    onMenuKeyDown,
  } = useSidebarPopover(enabled, "right-start");
  const triggerClass = rail
    ? "icon-rail-btn"
    : drawer
      ? "nav-item nav-item-drawer"
      : "nav-item";
  return (
    <>
      <Separator className={divider} />
      <Button
        variant="plain"
        className={triggerClass + " contacts-nav-trigger"}
        ref={trigger}
        aria-label={t("sidebar.contacts")}
        aria-haspopup="menu"
        aria-controls={geometry ? id : undefined}
        aria-expanded={!!geometry}
        onPointerEnter={(e) => {
          if (e.pointerType === "mouse") enter();
        }}
        onPointerLeave={leave}
        onKeyDown={onTriggerKeyDown}
        onClick={(e) => activate(e.detail === 0)}
      >
        {rail ? (
          <Icon name="users" size={15} />
        ) : (
          <>
            <span className="nav-item-main">
              <Icon name="users" size={drawer ? 13 : 14} />
              <span className="nav-item-label">{t("sidebar.contacts")}</span>
            </span>
            <span className="nav-count">{workspace.contacts.length}</span>
            <Icon name="chevronRight" size={13} />
          </>
        )}
      </Button>
      <Separator className={divider} />
      {geometry &&
        createPortal(
          <div
            className="sidebar-popup contacts-nav-popup"
            id={id}
            role="menu"
            ref={menu}
            aria-label={t("contacts.viewsSection")}
            data-side={geometry.side}
            style={{
              left: geometry.left,
              top: geometry.top,
              bottom: geometry.bottom,
              width: geometry.width,
              maxHeight: geometry.maxHeight,
            }}
            onPointerEnter={stop}
            onPointerLeave={leave}
            onKeyDown={onMenuKeyDown}
          >
            <div className="contacts-nav-views" role="group">
              <ContactViewItems
                onContactView={(view, group) => {
                  close();
                  onContactView(view, group);
                }}
              />
            </div>
          </div>,
          document.body,
        )}
    </>
  );
}
