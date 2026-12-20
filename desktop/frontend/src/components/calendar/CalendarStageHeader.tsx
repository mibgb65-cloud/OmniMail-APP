import { TodoCheck } from "../todo/TodoCheck";
import type { CalendarEvent } from "./calendarEvents";
import { Button } from "../ui/button";
import { Kbd } from "../ui/kbd";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { isoWeekNumber, utcOffsetLabels } from "./calendarDates";
import type { CalendarMode } from "./calendarEvents";

export function CalendarStageHeader({
  active,
  selectedDay,
  days,
  mode,
  conflictCount,
  onShift,
  onMode,
}: {
  active?: CalendarEvent;
  selectedDay: Date;
  days: Date[];
  mode: CalendarMode;
  conflictCount: number;
  onShift: (by: number) => void;
  onMode: (next: CalendarMode) => void;
}) {
  const { lang, t } = useI18n();
  const period = new Intl.DateTimeFormat(
    lang,
    mode === "month"
      ? { month: "long", year: "numeric" }
      : { month: "short", day: "2-digit" },
  );
  const { utc } = utcOffsetLabels(selectedDay);

  return (
    <>
      <header className="cal-row cal-main-head">
        <div className="cal-main-title-group">
          <div className="cal-period-stepper">
            <Button
              variant="plain"
              className="cal-nav-icon-btn"
              aria-label={t("calendar.prev")}
              onClick={() => onShift(-1)}
            >
              <Icon name="chevronLeft" size={13} />
            </Button>
            <strong className="cal-period-title">
              {mode === "month"
                ? period.format(selectedDay)
                : `${period.format(days[0])} – ${period.format(days.at(-1)!)}`}
            </strong>
            <Button
              variant="plain"
              className="cal-nav-icon-btn"
              aria-label={t("calendar.next")}
              onClick={() => onShift(1)}
            >
              <Icon name="chevronRight" size={13} />
            </Button>
          </div>
          <span className="cal-meta-pill">
            {t("calendar.weekMeta", {
              week: isoWeekNumber(selectedDay),
              offset: utc,
            })}
          </span>
          {conflictCount > 0 && (
            <span className="cal-conflict-pill">
              ⚠ {t("calendar.periodConflicts", { count: conflictCount })}
            </span>
          )}
        </div>
        <div className="cal-main-tools">
          <div className="cal-switch" aria-label={t("calendar.nav")}>
            {(["month", "week", "agenda"] as const).map((value) => (
              <Button
                variant="plain"
                key={value}
                aria-pressed={mode === value}
                className="cal-switch-btn"
                onClick={() => onMode(value)}
              >
                {t(`calendar.${value}`)}
              </Button>
            ))}
          </div>
          <Kbd className="cal-shortcut-kbd" aria-hidden="true">
            G C
          </Kbd>
        </div>
      </header>
      {active && (
        <div className="cal-current-task">
          <TodoCheck
            key={JSON.stringify([active.accountId, active.uid])}
            event={active}
            withLabel
          />
          <strong className="truncate" title={active.title}>
            {active.title}
          </strong>
        </div>
      )}
    </>
  );
}
