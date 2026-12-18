import { useEffect, useState } from "react";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { CalendarDetails } from "./CalendarDetails";
import { CalendarNoteModal } from "./CalendarNoteModal";
import { CalendarSidebar } from "./CalendarSidebar";
import { CalendarStageHeader } from "./CalendarStageHeader";
import { CalendarTimeline } from "./CalendarTimeline";
import {
  eventAnchorDate,
  newInvite,
  newInviteAtHour,
  shiftDay,
} from "./calendarDates";
import {
  calendarDays,
  matchesCalendarSearch,
  eventKey,
  eventsOnDay,
  seriesKey,
  eventSourceBucket,
  useCalendarEvents,
  type CalendarMode,
} from "./calendarEvents";
import {
  setSelectedCalendarDate,
  useCalendarSearch,
  useCalendarTarget,
  useSelectedCalendarDate,
} from "./calendarNavigation";
import { resolveEventSourceTag } from "./calendarSources";
import "./calendar.css";
import "./calendar-sidebar.css";
import "./calendar-timeline.css";
import "./calendar-items.css";
import "./calendar-month-agenda.css";
import "./calendar-details.css";
import "./calendar-components.css";
import "./calendar-cards.css";
import "./calendar-form.css";

export function CalendarWorkspace({
  readOnly = false,
}: {
  readOnly?: boolean;
}) {
  const { workspace } = useApp();
  const target = useCalendarTarget(workspace.activeProfileId);
  const saved = useSelectedCalendarDate(workspace.activeProfileId);
  return (
    <CalendarSpace
      key={`${workspace.activeProfileId}/${target?.revision ?? 0}`}
      readOnly={readOnly}
      initialDay={saved ? new Date(saved + "T12:00") : target?.date}
      initialSelection={
        target?.accountId
          ? eventKey({ accountId: target.accountId, uid: target.uid })
          : target?.uid
      }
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
  const [note, setNote] = useState<ComposeCalendarInput>();

  const localAccount =
    workspace.accounts.find(
      (a) => a.id === workspace.settings.defaultSendAccountId,
    )?.id ?? workspace.accounts[0]?.id;

  useEffect(() => {
    if (!readOnly)
      setSelectedCalendarDate(workspace.activeProfileId, selectedDay);
  }, [readOnly, selectedDay, workspace.activeProfileId]);

  const query = useCalendarSearch(workspace.activeProfileId)
    .trim()
    .toLowerCase();
  const days = calendarDays(selectedDay, mode);
  const { items, loading, failed } = useCalendarEvents(
    workspace.activeProfileId,
    days[0],
    shiftDay(days.at(-1)!, 1),
    !readOnly,
  );
  const matches = items.filter(
    (ev) =>
      !hidden.includes(eventSourceBucket(ev)) &&
      (!query || matchesCalendarSearch(ev, query)),
  );
  const isTarget = (ev: (typeof matches)[number]) =>
    seriesKey(ev) === initialSelection || ev.uid === initialSelection;
  const active =
    matches.find((ev) => eventKey(ev) === selected) ??
    eventsOnDay(matches, selectedDay).find(isTarget) ??
    matches.find(isTarget) ??
    matches[0];
  const conflictCount = matches.filter(
    (ev) => ev.conflict && ev.method !== "CANCEL",
  ).length;
  const shift = (by: number) =>
    setSelectedDay(
      mode === "month"
        ? new Date(selectedDay.getFullYear(), selectedDay.getMonth() + by, 1)
        : shiftDay(selectedDay, by * 7),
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
        canCreateLocal={Boolean(localAccount)}
        onOpenLocalNote={() => setNote(newInvite(selectedDay))}
      />
      <div className="panel-card cal-main">
        <CalendarStageHeader
          active={active}
          selectedDay={selectedDay}
          days={days}
          mode={mode}
          conflictCount={conflictCount}
          onShift={shift}
          onMode={setMode}
        />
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
            sourceLabel={(ev) =>
              resolveEventSourceTag(
                ev,
                workspace.accounts,
                lang,
                "AI",
                t("calendar.manualSource"),
              )
            }
            onPick={(event) => setSelected(eventKey(event))}
            onPickDay={setSelectedDay}
            onCreateSlot={
              localAccount
                ? (d, hr) => setNote(newInviteAtHour(d, hr))
                : undefined
            }
          />
        )}
      </div>
      <CalendarDetails
        event={active}
        canCreateLocal={Boolean(localAccount)}
        onCreateLocal={() => setNote(newInvite(selectedDay))}
      />
      <CalendarNoteModal
        note={note}
        accountId={localAccount}
        onChange={setNote}
        onClose={() => setNote(undefined)}
        onSaved={(saved) => setSelectedDay(eventAnchorDate(saved))}
      />
    </section>
  );
}
