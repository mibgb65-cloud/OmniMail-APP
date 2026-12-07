import { useI18n } from "../../i18n";
import type { EmailAccount } from "../../types/account";
import { CalendarRsvpButtons } from "./CalendarRsvpButtons";
import { eventTime } from "./calendarDates";
import { eventKey, type CalendarEvent } from "./calendarEvents";
import { resolveEventSourceTag } from "./calendarSources";

export function CalendarPendingQueue({
  pending,
  accounts,
  onSelect,
}: {
  pending: CalendarEvent[];
  accounts: EmailAccount[];
  onSelect: (key: string) => void;
}) {
  const { lang, t } = useI18n();
  return (
    <section className="cal-side-section">
      <div className="cal-row cal-section-head">
        <strong>{t("calendar.pendingQueue")}</strong>
        <span
          className={`cal-queue-badge ${pending.length > 0 ? "is-warn" : ""}`}
        >
          {pending.length > 0
            ? t("calendar.pendingTodo", { count: pending.length })
            : "0"}
        </span>
      </div>
      {pending.length === 0 ? (
        <div className="cal-pending-empty">{t("calendar.noPending")}</div>
      ) : (
        pending.map((ev) => {
          const src = resolveEventSourceTag(
            ev,
            accounts,
            lang,
            "AI",
            t("calendar.manualSource"),
          );
          return (
            <article
              key={eventKey(ev)}
              className="cal-pending-card"
              data-status={ev.conflict ? "conflict" : "free"}
            >
              <div className="cal-row cal-pending-top">
                <button
                  type="button"
                  className="cal-event-link truncate"
                  onClick={() => onSelect(eventKey(ev))}
                >
                  {ev.title}
                </button>
                <span
                  className="cal-pending-tag"
                  data-status={ev.conflict ? "conflict" : "free"}
                >
                  {ev.conflict
                    ? `▲ ${t("calendar.conflictShort")}`
                    : `● ${t("calendar.freeShort")}`}
                </span>
              </div>
              <small className="cal-pending-meta truncate">
                {eventTime(ev.startAtMs, ev.endAtMs, ev.isAllDay, lang)} · {src}
              </small>
              <CalendarRsvpButtons event={ev} compact />
            </article>
          );
        })
      )}
    </section>
  );
}
