import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";

export function CalendarRailEntry() {
  const { t } = useI18n();
  const { workspace } = useApp();
  const active = workspace.screen === "calendar";
  return (
    <button
      type="button"
      className={`icon-rail-btn ${active ? "active" : ""}`}
      aria-current={active ? "page" : undefined}
      aria-label={t("calendar.nav")}
      title={t("calendar.nav")}
      onClick={() => workspace.setScreen("calendar")}
    >
      <Icon name="calendar" size={15} />
    </button>
  );
}
