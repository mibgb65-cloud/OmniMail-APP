import {
  calendarEventProps,
  type CalendarSourceLookup,
} from "./calendarSources";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { CalendarAgendaView } from "./CalendarAgendaView";
import { dayKey } from "./calendarDates";
import {
  eventKey,
  eventsOnDay,
  eventStatus,
  type CalendarEvent,
} from "./calendarEvents";

export function CalendarMonthAgenda({
  mode,
  days,
  selectedDay,
  events,
  selected,
  sourceFor,
  onPick,
  onPickDay,
  onCreateSlot,
}: {
  mode: "month" | "agenda";
  days: Date[];
  selectedDay: Date;
  events: CalendarEvent[];
  selected?: string;
  sourceFor?: CalendarSourceLookup;
  onPick: (event: CalendarEvent) => void;
  onPickDay?: (day: Date) => void;
  onCreateSlot?: (day: Date, hour: number) => void;
}) {
  const { t } = useI18n();
  const todayKey = dayKey(new Date());
  const selectedDayKey = dayKey(selectedDay);
  const weekdays = t("common.weekdays").split(",");

  if (mode === "agenda") {
    return (
      <CalendarAgendaView
        days={days}
        events={events}
        selected={selected}
        sourceFor={sourceFor}
        onPick={onPick}
      />
    );
  }

  return (
    <div className="cal-month-wrap">
      <div className="cal-month-weekdays">
        {weekdays.map((wd) => (
          <span key={wd}>{wd}</span>
        ))}
      </div>
      <FadeScroll
        className="cal-month-scroll"
        surface="--bg-sheet"
        label={t("calendar.month")}
      >
        <div className="cal-month">
          {days.map((day) => {
            const key = dayKey(day);
            const dayItems = eventsOnDay(events, day);
            const shown = dayItems.slice(0, 3);
            const rest = dayItems.length - shown.length;
            return (
              <section
                key={key}
                className="cal-month-cell"
                data-other={day.getMonth() !== selectedDay.getMonth()}
                data-today={key === todayKey}
                data-selected={key === selectedDayKey}
                onClick={(e) => {
                  if (!(e.target as HTMLElement).closest("button"))
                    onPickDay?.(day);
                }}
              >
                <header className="cal-row cal-month-cell-head">
                  <span className="cal-month-day-num">
                    {String(day.getDate()).padStart(2, "0")}
                  </span>
                  {onCreateSlot && (
                    <Button
                      variant="plain"
                      className="cal-cell-add-btn"
                      aria-label={t("calendar.newNote")}
                      onClick={() => onCreateSlot(day, 9)}
                    >
                      +
                    </Button>
                  )}
                </header>
                <div className="cal-month-events">
                  {shown.map((ev) => (
                    <Button
                      variant="plain"
                      key={eventKey(ev)}
                      className="cal-item cal-month-chip"
                      data-done={Boolean(ev.completedAtMs)}
                      {...calendarEventProps(ev, sourceFor?.(ev))}
                      data-status={eventStatus(ev)}
                      aria-pressed={selected === eventKey(ev)}
                      onClick={() => onPick(ev)}
                    >
                      <strong className="truncate">
                        {ev.method === "CANCEL" &&
                          `[${t("calendar.cancelled")}] `}
                        {ev.completedAtMs ? "✓ " : ""}
                        {ev.title}
                      </strong>
                    </Button>
                  ))}
                  {rest > 0 && (
                    <small className="cal-month-more">+{rest}</small>
                  )}
                </div>
              </section>
            );
          })}
        </div>
      </FadeScroll>
    </div>
  );
}
