import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import {
  setCalendarSearch,
  useCalendarSearch,
} from "../calendar/calendarNavigation";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarSearch({ isMac }: { isMac: boolean }) {
  const { t } = useI18n();
  const { workspace, mailStore, workBuddyStore } = useApp();
  const { screen } = workspace;
  const isCalendar = screen === "calendar";
  const isWorkBuddy = screen === "workbuddy";
  const calendarQuery = useCalendarSearch(workspace.activeProfileId);
  const placeholder = isCalendar
    ? t("calendar.search")
    : screen === "contacts"
      ? t("topbar.searchContactsPlaceholder")
      : isWorkBuddy
        ? t("topbar.searchWorkBuddyPlaceholder")
        : screen === "muse"
          ? t("topbar.searchMusePlaceholder")
          : t("topbar.searchMailPlaceholder");
  const query = isCalendar
    ? calendarQuery
    : isWorkBuddy
      ? workBuddyStore.searchQuery
      : mailStore.searchQuery;
  const change = (value: string) => {
    if (isCalendar)
      setCalendarSearch(workspace.activeProfileId, value.slice(0, 256));
    else if (isWorkBuddy) workBuddyStore.setSearchQuery(value);
    else {
      if (value && screen !== "mail") workspace.setScreen("mail");
      mailStore.setSearchQuery(value);
    }
  };
  return (
    <div className="topbar-search-wrap">
      <Icon name="search" size={14} />
      <input
        className="topbar-search-input"
        value={query}
        onChange={(e) => change(e.target.value)}
        placeholder={placeholder}
        aria-label={placeholder}
      />
      {query && (
        <button
          type="button"
          className="icon-btn topbar-mini-icon"
          onClick={() => change("")}
          aria-label={t("topbar.clearSearch")}
        >
          <Icon name="x" size={12} />
        </button>
      )}
      {!isCalendar && (
        <Tooltip label={t("topbar.advancedSearch")}>
          <button
            type="button"
            className="icon-btn topbar-mini-icon"
            onClick={() => workspace.setOverlay({ type: "advanced-search" })}
            aria-label={t("topbar.advancedSearch")}
          >
            <Icon name="filter" size={13} />
          </button>
        </Tooltip>
      )}
      <Tooltip label={t("topbar.commandPalette")} shortcut="Ctrl+K">
        <button
          type="button"
          className="kbd topbar-kbd"
          onClick={() => workspace.setOverlay({ type: "command-palette" })}
        >
          {isMac ? "⌘K" : "Ctrl K"}
        </button>
      </Tooltip>
    </div>
  );
}
