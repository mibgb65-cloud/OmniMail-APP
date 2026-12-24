import type { CalendarSourceLookup } from "./calendarSources";
import { useEffect, useState, type CSSProperties } from "react";
import { useI18n } from "../../i18n";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { CalendarEventChip } from "./CalendarEventChip";
import { CalendarMonthAgenda } from "./CalendarMonthAgenda";
import { CalendarWeekHeader } from "./CalendarWeekHeader";
import { dayKey, shiftDay } from "./calendarDates";
import {
  eventKey,
  eventsOnDay,
  layoutDay,
  type CalendarEvent,
  type CalendarMode,
} from "./calendarEvents";
import "./calendar-timeline.css";
import "./calendar-items.css";
import "./calendar-month-agenda.css";

type Props = {
  days: Date[];
  mode: CalendarMode;
  selectedDay: Date;
  events: CalendarEvent[];
  selected?: string;
  sourceFor?: CalendarSourceLookup;
  onPick: (event: CalendarEvent) => void;
  onPickDay?: (day: Date) => void;
  onCreateSlot?: (day: Date, hour: number) => void;
};

function computeHourRange(
  days: Date[],
  perDay: CalendarEvent[][],
  toMinute: (at: number, d: Date) => number,
) {
  let firstHour = 9;
  let lastHour = 19;
  perDay.forEach((items, i) =>
    items.forEach((ev) => {
      if (ev.isAllDay) return;
      firstHour = Math.min(
        firstHour,
        Math.floor(toMinute(ev.startAtMs, days[i]) / 60),
      );
      lastHour = Math.max(
        lastHour,
        Math.ceil(toMinute(ev.endAtMs, days[i]) / 60),
      );
    }),
  );
  return {
    firstHour,
    hours: Array.from(
      { length: lastHour - firstHour },
      (_, i) => firstHour + i,
    ),
  };
}

export function CalendarTimeline(props: Props) {
  const { days, mode, selectedDay, events, sourceFor, onCreateSlot } = props;
  const { t } = useI18n();
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 60_000);
    return () => clearInterval(id);
  }, []);

  if (mode === "agenda" || mode === "month") {
    return (
      <CalendarMonthAgenda
        mode={mode}
        days={days}
        selectedDay={selectedDay}
        events={events}
        selected={props.selected}
        sourceFor={sourceFor}
        onPick={props.onPick}
        onPickDay={props.onPickDay}
        onCreateSlot={onCreateSlot}
      />
    );
  }

  const perDay = days.map((day) => eventsOnDay(events, day));
  const hourHeight = 68;
  const toMinute = (at: number, day: Date) => {
    if (at <= shiftDay(day, 0).getTime()) return 0;
    if (at >= shiftDay(day, 1).getTime()) return 1440;
    const d = new Date(at);
    return d.getHours() * 60 + d.getMinutes();
  };
  const { firstHour, hours } = computeHourRange(days, perDay, toMinute);
  const top = (minute: number) => ((minute - firstHour * 60) * hourHeight) / 60;
  const nowKey = dayKey(now);
  const hasTodayInWeek = days.some((d) => dayKey(d) === nowKey);
  const nowTopGlobal = top(now.getHours() * 60 + now.getMinutes());
  const nowClock = `${String(now.getHours()).padStart(2, "0")}:${String(now.getMinutes()).padStart(2, "0")}`;

  return (
    <div className="cal-week-stage">
      <CalendarWeekHeader
        days={days}
        perDay={perDay}
        now={now}
        selectedDay={selectedDay}
        selected={props.selected}
        sourceFor={sourceFor}
        onPick={props.onPick}
        onPickDay={props.onPickDay}
      />
      <FadeScroll
        className="cal-week-scroll"
        surface="--bg-sheet"
        label={t("calendar.week")}
      >
        <div
          className="cal-week-body"
          style={{ "--cal-hour": `${hourHeight}px` } as CSSProperties}
        >
          <div className="cal-hours">
            {hours.map((hour) => (
              <span key={hour}>{String(hour).padStart(2, "0")}:00</span>
            ))}
            {hasTodayInWeek &&
              nowTopGlobal >= 0 &&
              nowTopGlobal < hours.length * hourHeight && (
                <code className="cal-now-clock" style={{ top: nowTopGlobal }}>
                  {nowClock}
                </code>
              )}
          </div>
          <div className="cal-rails">
            {days.map((day, index) => {
              const today = dayKey(day) === nowKey;
              const nowTop = top(toMinute(now.getTime(), day));
              const positioned = layoutDay(
                perDay[index].filter((event) => !event.isAllDay),
                (at) => toMinute(at, day),
              );
              return (
                <div
                  key={dayKey(day)}
                  className="cal-day-rail"
                  data-today={today}
                  onClick={(e) => {
                    if (
                      !onCreateSlot ||
                      (e.target as HTMLElement).closest("button")
                    )
                      return;
                    const rect = e.currentTarget.getBoundingClientRect();
                    const offsetH = Math.floor(
                      Math.max(0, e.clientY - rect.top) / hourHeight,
                    );
                    onCreateSlot(
                      day,
                      Math.min(23, Math.max(0, firstHour + offsetH)),
                    );
                  }}
                >
                  {positioned.map(({ event, start, end, column, columns }) => (
                    <CalendarEventChip
                      key={eventKey(event)}
                      event={event}
                      selected={props.selected}
                      sourceFor={sourceFor}
                      onPick={props.onPick}
                      style={{
                        top: top(start) + 2,
                        height: Math.max(34, top(end) - top(start) - 4),
                        left: `calc(${(column * 100) / columns}% + 3px)`,
                        width: `calc(${100 / columns}% - 6px)`,
                      }}
                    />
                  ))}
                  {today &&
                    nowTop >= 0 &&
                    nowTop < hours.length * hourHeight && (
                      <span className="cal-now" style={{ top: nowTop }} />
                    )}
                </div>
              );
            })}
          </div>
        </div>
      </FadeScroll>
    </div>
  );
}
