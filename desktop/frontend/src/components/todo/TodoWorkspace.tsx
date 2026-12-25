import { useEffect, useMemo, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import {
  dayKey,
  eventAnchorDate,
  shiftDay,
  weekStart,
} from "../calendar/calendarDates";
import {
  useCalendarEvents,
  type CalendarEvent,
} from "../calendar/calendarEvents";
import {
  focusCalendarEvent,
  setCalendarSearch,
  setSelectedCalendarDate,
  useCalendarSearch,
  useSelectedCalendarDate,
} from "../calendar/calendarNavigation";
import { TodoComposer } from "./TodoComposer";
import { groupTasks, type TodoFilter } from "./todoModel";
import { TodoDay } from "./TodoDay";
import { TodoFilters } from "./TodoFilters";
import { ReplyQueue, useWeekReplies } from "../mail/followup/ReplyQueue";
import "./todo.css";
import "./todoRows.css";

export function TodoWorkspace({ readOnly = false }: { readOnly?: boolean }) {
  const { workspace } = useApp();
  return <TaskList key={workspace.activeProfileId} readOnly={readOnly} />;
}
function TaskList({ readOnly }: { readOnly: boolean }) {
  const { workspace, replyReminders } = useApp();
  const { lang, t } = useI18n();
  const profile = workspace.activeProfileId;
  const [today, setToday] = useState(() => new Date());
  const stored = useSelectedCalendarDate(profile);
  const day = useMemo(
    () => (stored ? new Date(stored + "T12:00") : today),
    [stored, today],
  );
  const revision = replyReminders?.queueRevision;
  const [choice, setChoice] = useState({
    revision,
    value: "all" as TodoFilter,
  });
  const filter = choice.revision === revision ? choice.value : "all";
  const setFilter = (value: TodoFilter) => setChoice({ revision, value });
  const start = weekStart(day);
  const end = shiftDay(start, 7);
  const query = useCalendarSearch(profile);
  const { items, loading, failed } = useCalendarEvents(
    profile,
    start,
    end,
    !readOnly,
  );
  const replies = useWeekReplies(start, end, today, query);
  useEffect(() => {
    if (readOnly) return;
    let next = shiftDay(today, 1).getTime();
    for (const event of items) {
      if (!event.isAllDay && event.endAtMs > today.getTime())
        next = Math.min(next, event.endAtMs);
    }
    const timer = window.setTimeout(
      () => setToday(new Date()),
      Math.max(1, next - Date.now()),
    );
    return () => window.clearTimeout(timer);
  }, [items, today, readOnly]);
  const tasks = useMemo(
    () => groupTasks(items, weekStart(day), filter, query, today),
    [items, day, filter, query, today],
  );
  const { groups, done } = tasks;
  const total = tasks.total + replies.length;
  const showReplies = filter !== "done" && replies.length > 0;
  const target =
    workspace.accounts.find(
      (a) => a.id === workspace.settings.defaultSendAccountId,
    ) ?? workspace.accounts[0];
  const select = (date: Date) => setSelectedCalendarDate(profile, date);
  const showCalendar = (event?: CalendarEvent) => {
    focusCalendarEvent(
      profile,
      event ? eventAnchorDate(event) : day,
      event?.uid ?? "",
      "week",
      event?.accountId,
    );
    workspace.setScreen("calendar");
  };
  const dateFormat = new Intl.DateTimeFormat(lang, {
    month: "short",
    day: "numeric",
  });
  return (
    <section
      className="panel-card todo-workspace sheet-pane"
      inert={readOnly}
      aria-label={t("calendar.todoNav")}
    >
      <header className="todo-head">
        <h1>{t("calendar.todoNav")}</h1>
        <div className="todo-period">
          <Button
            variant="icon"
            aria-label={t("calendar.todoPrevious")}
            onClick={() => select(shiftDay(day, -7))}
          >
            <Icon name="chevronLeft" size={14} />
          </Button>
          <strong>
            {dateFormat.format(start)} – {dateFormat.format(shiftDay(start, 6))}
          </strong>
          <Button
            variant="icon"
            aria-label={t("calendar.todoNext")}
            onClick={() => select(shiftDay(day, 7))}
          >
            <Icon name="chevronRight" size={14} />
          </Button>
        </div>
        <Button variant="secondary" size="sm" onClick={() => select(today)}>
          {t("calendar.today")}
        </Button>
        <Button
          className="todo-calendar"
          variant="secondary"
          size="sm"
          onClick={() => showCalendar()}
        >
          <Icon name="calendar" size={14} />
          {t("calendar.todoSync")}
        </Button>
      </header>
      <FadeScroll label={t("calendar.todoNav")} className="todo-scroll">
        <div className="todo-content">
          <TodoFilters
            total={total}
            done={done}
            filter={filter}
            onChange={setFilter}
          />
          {filter !== "done" && <ReplyQueue rows={replies} />}
          <TodoComposer
            accountId={target?.id}
            day={day}
            onDay={select}
            onAdded={(date) => {
              select(date);
              setFilter("all");
              setCalendarSearch(profile, "");
            }}
          />
          {loading || failed || (!groups.length && !showReplies) ? (
            <div className="todo-empty" role="status">
              <Icon name={failed ? "alertCircle" : "checkCircle"} size={30} />
              <strong>
                {t(
                  loading
                    ? "calendar.loading"
                    : failed
                      ? "calendar.failed"
                      : query || filter !== "all"
                        ? "calendar.todoNothing"
                        : "calendar.todoEmpty",
                )}
              </strong>
            </div>
          ) : (
            groups.map((group) => (
              <TodoDay
                key={dayKey(group.day)}
                day={group.day}
                now={today}
                rows={group.rows}
                onPick={showCalendar}
              />
            ))
          )}
        </div>
      </FadeScroll>
    </section>
  );
}
