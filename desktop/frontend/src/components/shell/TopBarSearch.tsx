import { Button } from "../ui/button";
import { Input } from "../ui/input";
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
  const isCalendar = screen === "calendar" || screen === "todo";
  const isWorkBuddy = screen === "workbuddy";
  const calendarQuery = useCalendarSearch(workspace.activeProfileId);
  const placeholder =
    screen === "todo"
      ? t("calendar.todoSearch")
      : isCalendar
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
      <Input
        variant="plain"
        className="topbar-search-input"
        value={query}
        onChange={(e) => change(e.target.value)}
        placeholder={placeholder}
        aria-label={placeholder}
      />
      {query && (
        <Button
          variant="icon"
          className="topbar-mini-icon"
          onClick={() => change("")}
          aria-label={t("topbar.clearSearch")}
        >
          <Icon name="x" size={12} />
        </Button>
      )}
      {!isCalendar && (
        <Tooltip label={t("topbar.advancedSearch")}>
          <Button
            variant="icon"
            className="topbar-mini-icon"
            onClick={() => workspace.setOverlay({ type: "advanced-search" })}
            aria-label={t("topbar.advancedSearch")}
          >
            <Icon name="filter" size={13} />
          </Button>
        </Tooltip>
      )}
      <Tooltip label={t("topbar.commandPalette")} shortcut="Ctrl+K">
        <Button
          variant="plain"
          className="kbd topbar-kbd"
          onClick={() => workspace.setOverlay({ type: "command-palette" })}
        >
          {isMac ? "⌘K" : "Ctrl K"}
        </Button>
      </Tooltip>
    </div>
  );
}
