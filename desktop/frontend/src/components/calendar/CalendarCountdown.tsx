import { Button } from "../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { shiftDay } from "./calendarDates";
import { useCalendarEvents } from "./calendarEvents";
import { focusCalendarEvent } from "./calendarNavigation";
import "./calendar.css";

export function CalendarCountdown() {
  const { t } = useI18n();
  const { workspace } = useApp();
  const [now, setNow] = useState(() => new Date());
  const enabled = workspace.settings.calendarCountdown !== false;
  const { items } = useCalendarEvents(
    workspace.activeProfileId,
    shiftDay(now, 0),
    shiftDay(now, 2),
    enabled,
  );
  useEffect(() => {
    if (!enabled) return;
    const id = setInterval(() => setNow(new Date()), 15000);
    return () => clearInterval(id);
  }, [enabled]);
  const next =
    enabled &&
    items.find(
      (item) =>
        !item.completedAtMs &&
        !item.isAllDay &&
        item.startAtMs > now.getTime() &&
        item.method !== "CANCEL" &&
        ["accepted", "tentative", "organizer"].includes(item.rsvp),
    );
  if (!next) return null;
  const label = t("calendar.nextIn", {
    minutes: Math.ceil((next.startAtMs - now.getTime()) / 60000),
    title: next.title,
  });
  return (
    <Button
      variant="plain"
      title={label}
      className="pill pill-accent cal-countdown"
      onClick={() => {
        focusCalendarEvent(
          workspace.activeProfileId,
          new Date(next.startAtMs),
          next.uid,
          undefined,
          next.accountId,
        );
        workspace.setScreen("calendar");
      }}
    >
      <Icon name="clock" size={12} />
      <span className="truncate">{label}</span>
    </Button>
  );
}
