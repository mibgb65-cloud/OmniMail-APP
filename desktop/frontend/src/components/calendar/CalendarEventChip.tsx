import { Button } from "../ui/button";
import type { CSSProperties } from "react";
import { useI18n } from "../../i18n";
import { eventTime } from "./calendarDates";
import { eventKey, eventStatus, type CalendarEvent } from "./calendarEvents";

export function CalendarEventChip({
  event,
  selected,
  sourceLabel,
  allDayChip = false,
  style,
  onPick,
}: {
  event: CalendarEvent;
  selected?: string;
  sourceLabel?: (event: CalendarEvent) => string;
  allDayChip?: boolean;
  style?: CSSProperties;
  onPick: (event: CalendarEvent) => void;
}) {
  const { lang, t } = useI18n();
  const isSelected = selected === eventKey(event);
  const st = eventStatus(event);
  const src = sourceLabel?.(event) ?? "";
  const rsvpText =
    event.method === "CANCEL"
      ? t("calendar.cancelled")
      : event.conflict
        ? `${t("calendar.conflict")} · ${t(`calendar.${event.rsvp === "pending" ? "pending" : "tentative"}`)}`
        : [
            event.rsvp === "accepted"
              ? `✓ ${t("calendar.accepted")}`
              : event.rsvp === "tentative"
                ? `● ${t("calendar.tentative")}`
                : event.rsvp === "organizer"
                  ? `★ ${t("calendar.organizer")}`
                  : "",
            event.location || src,
          ]
            .filter(Boolean)
            .join(" · ");

  return (
    <Button
      variant="plain"
      className={`cal-item ${allDayChip ? "cal-allday-chip" : ""}`}
      data-done={Boolean(event.completedAtMs)}
      title={event.title}
      data-status={st}
      aria-pressed={isSelected}
      onClick={(e) => {
        e.stopPropagation();
        onPick(event);
      }}
      style={style}
    >
      <span className="cal-item-head">
        <strong className="truncate">
          {event.method === "CANCEL" && `[${t("calendar.cancelled")}] `}
          {event.completedAtMs ? "✓ " : ""}
          {event.title}
        </strong>
        {isSelected && !allDayChip && (
          <em className="cal-item-sel">{t("calendar.selectedBadge")}</em>
        )}
      </span>
      {!allDayChip && (
        <small className="cal-item-time">
          {eventTime(event.startAtMs, event.endAtMs, false, lang)}
        </small>
      )}
      {!allDayChip && rsvpText && (
        <span className="cal-item-meta truncate">{rsvpText}</span>
      )}
    </Button>
  );
}
