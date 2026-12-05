import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { CalendarDetails } from "./CalendarDetails";
import { CalendarSidebar } from "./CalendarSidebar";
import { CalendarTimeline } from "./CalendarTimeline";
import { shiftDay } from "./calendarDates";
import {
  calendarDays,
  eventKey,
  useCalendarEvents,
  type CalendarMode,
} from "./calendarEvents";
import {
  setSelectedCalendarDate,
  useCalendarSearch,
  useCalendarTarget,
} from "./calendarNavigation";
import "./calendar.css";
import "./calendar-timeline.css";
import "./calendar-components.css";

export function CalendarWorkspace({
  readOnly = false,
}: {
  readOnly?: boolean;
}) {
  const { workspace } = useApp();
  const target = useCalendarTarget(workspace.activeProfileId);
  return (
    <CalendarSpace
      key={`${workspace.activeProfileId}/${target?.revision ?? 0}`}
      readOnly={readOnly}
      initialDay={target?.date}
      initialSelection={target?.uid}
      initialMode={target?.view}
    />
  );
}

function CalendarSpace({
  readOnly,
  initialDay,
  initialSelection,
  initialMode,
}: {
  readOnly: boolean;
  initialDay?: Date;
  initialSelection?: string;
  initialMode?: CalendarMode;
}) {
  const { workspace } = useApp();
  const { t, lang } = useI18n();
  const [selectedDay, setSelectedDay] = useState(
    () => initialDay ?? new Date(),
  );
  const [mode, setMode] = useState<CalendarMode>(() => initialMode ?? "week");
  const [selected, setSelected] = useState("");
  const [hidden, setHidden] = useState<string[]>([]);
  useEffect(() => {
    if (!readOnly)
      setSelectedCalendarDate(workspace.activeProfileId, selectedDay);
  }, [readOnly, selectedDay, workspace.activeProfileId]);
  const query = useCalendarSearch(workspace.activeProfileId)
    .trim()
    .toLocaleLowerCase(lang);
  const days = calendarDays(selectedDay, mode);
  const { items, loading, failed } = useCalendarEvents(
    workspace.activeProfileId,
    days[0],
    shiftDay(days.at(-1)!, 1),
    !readOnly,
  );
  const matches = items.filter(
    (ev) =>
      !hidden.includes(
        ev.source === "ai_extracted" || ev.source === "manual"
          ? ev.source
          : ev.accountId,
      ) &&
      (!query ||
        [
          ev.title,
          ev.meetingLink,
          ev.location,
          ev.organizerName,
          ev.mailSubject,
          ev.mailSnippet,
          ...(ev.attendees ?? []).map((a) => `${a.name} ${a.email ?? ""}`),
        ].some((text) => text.toLocaleLowerCase(lang).includes(query))),
  );
  const active =
    matches.find((ev) => eventKey(ev) === selected) ??
    matches.find((ev) => ev.uid === initialSelection) ??
    matches[0];
  const shift = (by: number) => {
    if (mode === "month")
      setSelectedDay(
        new Date(selectedDay.getFullYear(), selectedDay.getMonth() + by, 1),
      );
    else setSelectedDay(shiftDay(selectedDay, by * 7));
  };
  const period = new Intl.DateTimeFormat(
    lang,
    mode === "month"
      ? { month: "long", year: "numeric" }
      : { month: "short", day: "numeric" },
  );
  return (
    <section
      className="calendar-workspace"
      aria-label={t("calendar.nav")}
      inert={readOnly}
    >
      <CalendarSidebar
        day={selectedDay}
        onDay={setSelectedDay}
        items={items}
        visible={matches}
        hidden={hidden}
        onHidden={setHidden}
        onSelect={setSelected}
      />
      <div className="panel-card cal-main">
        <header className="cal-row cal-main-head">
          <div className="cal-row">
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              aria-label={t("calendar.prev")}
              onClick={() => shift(-1)}
            >
              ‹
            </button>
            <strong>
              {mode === "month"
                ? period.format(selectedDay)
                : `${period.format(days[0])} – ${period.format(days.at(-1)!)}`}
            </strong>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              aria-label={t("calendar.next")}
              onClick={() => shift(1)}
            >
              ›
            </button>
          </div>
          <div className="cal-switch" aria-label={t("calendar.nav")}>
            {(["month", "week", "agenda"] as const).map((value) => (
              <button
                type="button"
                key={value}
                aria-pressed={mode === value}
                className="btn btn-ghost btn-sm"
                onClick={() => setMode(value)}
              >
                {t(`calendar.${value}`)}
              </button>
            ))}
          </div>
        </header>
        {loading || failed ? (
          <p className="cal-empty" role="status">
            {t(failed ? "calendar.failed" : "calendar.loading")}
          </p>
        ) : (
          <CalendarTimeline
            days={days}
            mode={mode}
            selectedDay={selectedDay}
            events={matches}
            selected={active && eventKey(active)}
            onPick={(event) => setSelected(eventKey(event))}
          />
        )}
      </div>
      <CalendarDetails event={active} />
    </section>
  );
}
