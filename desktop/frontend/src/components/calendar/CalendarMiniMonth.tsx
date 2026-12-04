import { useI18n } from "../../i18n";
import { dayKey } from "./calendarDates";
import { calendarDays } from "./calendarEvents";

export function CalendarMiniMonth({
  day,
  onPick,
}: {
  day: Date;
  onPick: (next: Date) => void;
}) {
  const { lang, t } = useI18n();
  const days = calendarDays(day, "month");
  const today = dayKey(new Date());
  const title = new Intl.DateTimeFormat(lang, {
    month: "long",
    year: "numeric",
  });
  const weekday = new Intl.DateTimeFormat(lang, { weekday: "short" });
  const jump = (by: number) =>
    onPick(new Date(day.getFullYear(), day.getMonth() + by, 1));
  return (
    <>
      <header className="cal-row cal-mini-head">
        <strong>{title.format(day)}</strong>
        <div className="cal-row">
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            aria-label={t("calendar.prev")}
            onClick={() => jump(-1)}
          >
            ‹
          </button>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => onPick(new Date())}
          >
            {t("calendar.today")}
          </button>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            aria-label={t("calendar.next")}
            onClick={() => jump(1)}
          >
            ›
          </button>
        </div>
      </header>
      <div className="cal-mini-grid">
        {days.slice(0, 7).map((day) => (
          <small key={dayKey(day)}>{weekday.format(day)}</small>
        ))}
        {days.map((date) => (
          <button
            type="button"
            key={dayKey(date)}
            aria-label={dayKey(date)}
            aria-pressed={dayKey(date) === dayKey(day)}
            aria-current={dayKey(date) === today ? "date" : undefined}
            data-other={date.getMonth() !== day.getMonth()}
            onClick={() => onPick(date)}
          >
            {date.getDate()}
          </button>
        ))}
      </div>
    </>
  );
}
