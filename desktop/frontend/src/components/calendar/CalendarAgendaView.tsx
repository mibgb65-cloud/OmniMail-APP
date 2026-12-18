import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { dayKey, eventTime } from "./calendarDates";
import {
  eventKey,
  eventsOnDay,
  eventStatus,
  type CalendarEvent,
} from "./calendarEvents";

export function CalendarAgendaView({
  days,
  events,
  selected,
  sourceLabel,
  onPick,
}: {
  days: Date[];
  events: CalendarEvent[];
  selected?: string;
  sourceLabel?: (ev: CalendarEvent) => string;
  onPick: (event: CalendarEvent) => void;
}) {
  const { lang, t } = useI18n();
  const todayKey = dayKey(new Date());
  const agendaDayFmt = new Intl.DateTimeFormat(lang, {
    month: "short",
    day: "numeric",
    weekday: "short",
  });

  return (
    <FadeScroll className="cal-agenda-scroll" label={t("calendar.agenda")}>
      <div className="cal-agenda">
        {events.length ? (
          days.map((day) => {
            const dayItems = eventsOnDay(events, day);
            if (!dayItems.length) return null;
            const isToday = dayKey(day) === todayKey;
            return (
              <section key={dayKey(day)} className="cal-agenda-group">
                <header className="cal-row cal-agenda-head">
                  <h3>
                    {agendaDayFmt.format(day)}
                    {isToday && (
                      <span className="cal-today-tag">
                        {t("calendar.today")}
                      </span>
                    )}
                  </h3>
                  <small>{dayItems.length}</small>
                </header>
                <div className="cal-agenda-list">
                  {dayItems.map((ev) => {
                    const st = eventStatus(ev);
                    const statusKey =
                      ev.method === "CANCEL"
                        ? "cancelled"
                        : ev.conflict
                          ? "conflict"
                          : ev.rsvp === "tentative" || ev.rsvp === "pending"
                            ? ev.rsvp
                            : "accepted";
                    return (
                      <Button
                        variant="plain"
                        key={eventKey(ev)}
                        className="cal-item cal-agenda-card"
                        data-done={Boolean(ev.completedAtMs)}
                        title={ev.title}
                        data-status={st}
                        aria-pressed={selected === eventKey(ev)}
                        onClick={() => onPick(ev)}
                      >
                        <span className="cal-agenda-time">
                          {ev.isAllDay
                            ? t("calendar.allDay")
                            : eventTime(ev.startAtMs, ev.endAtMs, false, lang)}
                        </span>
                        <span className="cal-agenda-body">
                          <strong className="truncate">
                            {ev.method === "CANCEL" &&
                              `[${t("calendar.cancelled")}] `}
                            {ev.completedAtMs ? "✓ " : ""}
                            {ev.title}
                          </strong>
                          <small className="truncate">
                            {[ev.location, sourceLabel?.(ev)]
                              .filter(Boolean)
                              .join(" · ")}
                          </small>
                        </span>
                        <span className="cal-inline-status" data-status={st}>
                          {t(`calendar.${statusKey}`)}
                        </span>
                      </Button>
                    );
                  })}
                </div>
              </section>
            );
          })
        ) : (
          <div className="cal-stage-empty">
            <Icon name="calendar" size={22} />
            <strong>{t("calendar.empty")}</strong>
            <span>{t("calendar.pickEventSub")}</span>
          </div>
        )}
      </div>
    </FadeScroll>
  );
}
