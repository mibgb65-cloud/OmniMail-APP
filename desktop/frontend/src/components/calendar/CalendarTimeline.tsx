import { useEffect, useState, type CSSProperties } from "react";
import { useI18n } from "../../i18n";
import { dayKey, eventTime, shiftDay } from "./calendarDates";
import {
  eventKey,
  eventsOnDay,
  eventStatus,
  layoutDay,
  type CalendarEvent,
  type CalendarMode,
} from "./calendarEvents";

type Props = {
  days: Date[];
  mode: CalendarMode;
  selectedDay: Date;
  events: CalendarEvent[];
  selected?: string;
  onPick: (event: CalendarEvent) => void;
};

export function CalendarTimeline(props: Props) {
  const { days, mode, selectedDay, events } = props;
  const { lang, t } = useI18n();
  const [now, setNow] = useState(() => new Date());
  useEffect(() => {
    const id = setInterval(() => setNow(new Date()), 60_000);
    return () => clearInterval(id);
  }, []);
  const weekday = new Intl.DateTimeFormat(lang, {
    weekday: "short",
    day: "numeric",
  });
  const chip = (event: CalendarEvent, style?: CSSProperties) => (
    <button
      type="button"
      key={eventKey(event)}
      className="cal-item"
      data-status={eventStatus(event)}
      aria-pressed={props.selected === eventKey(event)}
      onClick={() => props.onPick(event)}
      style={style}
    >
      <strong>
        {event.method === "CANCEL" && `[${t("calendar.cancelled")}] `}
        {event.title}
      </strong>
      <small>
        {event.isAllDay
          ? t("calendar.allDay")
          : eventTime(event.startAtMs, event.endAtMs, false, lang)}
      </small>
    </button>
  );
  if (mode === "agenda") {
    return (
      <div className="cal-agenda">
        {events.length ? (
          days.map((day) => {
            const items = eventsOnDay(events, day);
            return (
              items.length > 0 && (
                <section key={dayKey(day)}>
                  <h3>{weekday.format(day)}</h3>
                  {items.map((ev) => chip(ev))}
                </section>
              )
            );
          })
        ) : (
          <p className="cal-empty">{t("calendar.empty")}</p>
        )}
      </div>
    );
  }
  if (mode === "month") {
    return (
      <div className="cal-month">
        {days.map((day) => (
          <section
            key={dayKey(day)}
            data-other={day.getMonth() !== selectedDay.getMonth()}
          >
            <strong>{weekday.format(day)}</strong>
            {eventsOnDay(events, day).map((ev) => chip(ev))}
          </section>
        ))}
      </div>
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
  const hours = Array.from(
    { length: lastHour - firstHour },
    (_, i) => firstHour + i,
  );
  const top = (minute: number) => ((minute - firstHour * 60) * hourHeight) / 60;
  return (
    <div className="cal-week-scroll">
      <div
        className="cal-week"
        style={{ "--cal-hour": `${hourHeight}px` } as CSSProperties}
      >
        <span />
        <div className="cal-week-head">
          {days.map((day) => (
            <strong key={dayKey(day)} data-today={dayKey(day) === dayKey(now)}>
              {weekday.format(day)}
            </strong>
          ))}
        </div>
        <span className="cal-hours-label">{t("calendar.allDay")}</span>
        <div className="cal-all-day">
          {days.map((day, index) => (
            <div key={dayKey(day)}>
              {perDay[index].filter((ev) => ev.isAllDay).map((ev) => chip(ev))}
            </div>
          ))}
        </div>
        <div className="cal-hours">
          {hours.map((hour) => (
            <span key={hour}>{String(hour).padStart(2, "0")}:00</span>
          ))}
        </div>
        <div className="cal-rails">
          {days.map((day, index) => {
            const today = dayKey(day) === dayKey(now);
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
              >
                {positioned.map(({ event, start, end, column, columns }) =>
                  chip(event, {
                    top: top(start),
                    height: Math.max(28, top(end) - top(start) - 3),
                    left: `${(column * 100) / columns}%`,
                    width: `${100 / columns}%`,
                  }),
                )}
                {today && nowTop >= 0 && nowTop < hours.length * hourHeight && (
                  <span className="cal-now" style={{ top: nowTop }} />
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
