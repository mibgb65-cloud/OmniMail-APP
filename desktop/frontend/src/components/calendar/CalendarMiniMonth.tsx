import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { dayKey } from "./calendarDates";
import { calendarDays } from "./calendarEvents";

export function CalendarMiniMonth({
  day,
  eventDaySet,
  canCreateLocal,
  onPick,
  onNewInvite,
  onNewLocal,
}: {
  day: Date;
  eventDaySet: ReadonlySet<string>;
  canCreateLocal: boolean;
  onPick: (next: Date) => void;
  onNewInvite: () => void;
  onNewLocal: () => void;
}) {
  const { lang, t } = useI18n();
  const days = calendarDays(day, "month");
  const today = dayKey(new Date());
  const selected = dayKey(day);
  const weekdays = t("common.weekdays").split(",");
  const title = new Intl.DateTimeFormat(lang, {
    month: "long",
    year: "numeric",
  });
  const jump = (by: number) =>
    onPick(new Date(day.getFullYear(), day.getMonth() + by, 1));

  return (
    <div className="cal-side-top">
      <header className="cal-row cal-mini-head">
        <strong className="cal-mini-title">{title.format(day)}</strong>
        <div className="cal-mini-nav">
          <Button
            variant="plain"
            className="cal-nav-icon-btn"
            aria-label={t("calendar.prev")}
            onClick={() => jump(-1)}
          >
            <Icon name="chevronLeft" size={12} />
          </Button>
          <Button
            variant="plain"
            className="cal-today-pill"
            onClick={() => onPick(new Date())}
          >
            {t("calendar.today")}
          </Button>
          <Button
            variant="plain"
            className="cal-nav-icon-btn"
            aria-label={t("calendar.next")}
            onClick={() => jump(1)}
          >
            <Icon name="chevronRight" size={12} />
          </Button>
        </div>
      </header>

      <div className="cal-create-row">
        <Button
          variant="plain"
          className="cal-cta-primary"
          onClick={onNewInvite}
        >
          <Icon name="plus" size={14} />
          <span className="truncate">{t("calendar.newEvent")}</span>
        </Button>
        <Tooltip label={t("calendar.newNote")} placement="top">
          <Button
            variant="plain"
            className="cal-cta-note"
            aria-label={t("calendar.newNote")}
            disabled={!canCreateLocal}
            onClick={onNewLocal}
          >
            <Icon name="calendar" size={15} />
          </Button>
        </Tooltip>
      </div>

      <div className="cal-mini-grid">
        {weekdays.map((wd) => (
          <small key={wd}>{wd}</small>
        ))}
        {days.map((date) => {
          const key = dayKey(date);
          const other = date.getMonth() !== day.getMonth();
          const isWeekend = date.getDay() === 0 || date.getDay() === 6;
          return (
            <Button
              variant="plain"
              key={key}
              aria-label={key}
              aria-pressed={key === selected}
              aria-current={key === today ? "date" : undefined}
              data-other={other}
              data-weekend={!other && isWeekend}
              data-has-event={eventDaySet.has(key)}
              onClick={() => onPick(date)}
            >
              <span>{String(date.getDate()).padStart(2, "0")}</span>
            </Button>
          );
        })}
      </div>
    </div>
  );
}
