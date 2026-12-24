import { Button } from "../ui/button";
import { Separator } from "../ui/separator";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function CalendarRailEntry({
  layout = "rail",
}: {
  layout?: "wide" | "drawer" | "rail";
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const rail = layout === "rail";
  const drawer = layout === "drawer";
  const items = [
    ["calendar", "calendar", t("calendar.nav")],
    ["todo", "checkCircle", t("calendar.todoNav")],
  ] as const;
  return (
    <>
      <Separator className={rail ? "icon-rail-divider" : "sidebar-divider"} />
      <nav
        className={
          rail ? "icon-rail-stack planner-nav" : "nav-section planner-nav"
        }
        aria-label={t("calendar.planner")}
      >
        {items.map(([route, icon, label]) => {
          const active =
            (!rail || !workspace.leftNavOpen) && workspace.screen === route;
          const cls = rail
            ? "icon-rail-btn"
            : drawer
              ? "nav-item nav-item-drawer"
              : "nav-item";
          const button = (
            <Button
              variant="plain"
              key={route}
              className={cls + (active ? " active" : "")}
              aria-label={label}
              data-nav-current={active}
              aria-current={active ? "page" : undefined}
              onClick={() => {
                if (drawer) workspace.setLeftNavOpen(false);
                workspace.setScreen(route);
              }}
            >
              {rail ? (
                <Icon name={icon} size={15} />
              ) : (
                <span className="nav-item-main">
                  <Icon name={icon} size={drawer ? 13 : 14} />
                  <span className="nav-item-label">{label}</span>
                </span>
              )}
            </Button>
          );
          return rail ? (
            <Tooltip key={route} label={label} placement="right">
              {button}
            </Tooltip>
          ) : (
            button
          );
        })}
      </nav>
    </>
  );
}
