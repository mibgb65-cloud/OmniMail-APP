import type { CalendarSourceLookup } from "./calendarSources";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { CalendarEventChip } from "./CalendarEventChip";
import { dayKey, utcOffsetLabels } from "./calendarDates";
import { eventKey, type CalendarEvent } from "./calendarEvents";

export function CalendarWeekHeader({
  days,
  perDay,
  now,
  selectedDay,
  selected,
  sourceFor,
  onPick,
  onPickDay,
}: {
  days: Date[];
  perDay: CalendarEvent[][];
  now: Date;
  selectedDay: Date;
  selected?: string;
  sourceFor?: CalendarSourceLookup;
  onPick: (event: CalendarEvent) => void;
  onPickDay?: (day: Date) => void;
}) {
  const { lang, t } = useI18n();
  const weekdayOnly = new Intl.DateTimeFormat(lang, { weekday: "short" });
  const hasAllDay = perDay.some((list) => list.some((ev) => ev.isAllDay));
  const nowKey = dayKey(now);

  return (
    <>
      {hasAllDay && (
        <div className="cal-week-band cal-allday-band">
          <span className="cal-gutter-label">{t("calendar.allDay")}</span>
          <div className="cal-all-day">
            {days.map((day, idx) => (
              <div key={dayKey(day)}>
                {perDay[idx]
                  .filter((ev) => ev.isAllDay)
                  .map((ev) => (
                    <CalendarEventChip
                      key={eventKey(ev)}
                      event={ev}
                      selected={selected}
                      sourceFor={sourceFor}
                      allDayChip
                      onPick={onPick}
                    />
                  ))}
              </div>
            ))}
          </div>
        </div>
      )}

      <div className="cal-week-band cal-weekday-band">
        <span className="cal-gutter-label">{utcOffsetLabels(now).gmt}</span>
        <div className="cal-week-head">
          {days.map((day) => {
            const key = dayKey(day);
            const isToday = key === nowKey;
            return (
              <Button
                variant="plain"
                key={key}
                className="cal-weekday-pill"
                data-today={isToday}
                data-selected={key === dayKey(selectedDay)}
                onClick={() => onPickDay?.(day)}
              >
                <span>{weekdayOnly.format(day)}</span>
                <code>{String(day.getDate()).padStart(2, "0")}</code>
                {isToday && (
                  <em className="cal-weekday-today">· {t("calendar.today")}</em>
                )}
              </Button>
            );
          })}
        </div>
      </div>
    </>
  );
}
