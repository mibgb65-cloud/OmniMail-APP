import { useI18n } from "../../i18n";
import { mailApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { CalendarJoinActions } from "./CalendarJoinActions";
import { CalendarPreferences } from "./CalendarPreferences";
import { CalendarSourceMail } from "./CalendarSourceMail";
import { CalendarRsvpButtons, responses } from "./CalendarRsvpButtons";
import { eventTime } from "./calendarDates";
import type { CalendarEvent } from "./calendarEvents";

export function CalendarDetails({ event }: { event?: CalendarEvent }) {
  const { lang, t } = useI18n();
  const { toastStore } = useApp();
  const onError = (error: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: t("calendar.failed"),
      detail: parseBackendError(error).message,
    });
  if (!event)
    return (
      <aside className="panel-card cal-details">
        <h2>{t("calendar.details")}</h2>
        <p className="text-muted">{t("calendar.pickEvent")}</p>
        <CalendarPreferences />
      </aside>
    );
  const date = new Intl.DateTimeFormat(lang, {
    dateStyle: "medium",
    timeZone: event.isAllDay ? "UTC" : undefined,
  });
  const attendees = event.attendees ?? [];
  return (
    <aside className="panel-card cal-details">
      <header className="cal-row cal-subhead">
        <h2>{t("calendar.details")}</h2>
        <span className="pill pill-accent">
          {event.method === "CANCEL"
            ? t("calendar.cancelled")
            : `SEQ:${event.sequence}`}
        </span>
      </header>
      <section className="cal-detail-card">
        <h3>{event.title}</h3>
        <p>
          {date.format(event.startAtMs)} ·{" "}
          {eventTime(event.startAtMs, event.endAtMs, event.isAllDay, lang)}
        </p>
        {event.location && <p>{event.location}</p>}
        {event.prevStartAtMs > 0 && (
          <p>
            {t("calendar.previous")}: {date.format(event.prevStartAtMs)} ·{" "}
            {eventTime(
              event.prevStartAtMs,
              event.prevEndAtMs,
              event.isAllDay,
              lang,
            )}
          </p>
        )}
        {event.conflict && (
          <span className="cal-inline-status" data-status="conflict">
            {t("calendar.conflict")}
          </span>
        )}
        <div className="cal-action-group">
          {event.method !== "CANCEL" && (
            <CalendarJoinActions
              link={event.meetingLink}
              onError={onError}
              primary
            />
          )}
          {event.messageId && event.source !== "ai_extracted" && (
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => {
                void mailApi.exportMeetingICS(event.messageId).catch(onError);
              }}
            >
              {t("calendar.export")}
            </button>
          )}
        </div>
      </section>
      <CalendarRsvpButtons key={event.messageId} event={event} />
      {event.description && (
        <p className="cal-description">{event.description}</p>
      )}
      {attendees.length > 0 && (
        <section className="cal-attendees">
          <h3>{t("reader.icsAttendeesCount", { count: attendees.length })}</h3>
          {attendees.map((a, i) => (
            <div key={a.email ?? `${a.name}/${i}`} className="cal-row">
              <span title={a.email}>{a.name}</span>
              <span className="cal-inline-status" data-status={a.status}>
                {t(
                  responses.find((status) => status === a.status)
                    ? `calendar.${a.status as (typeof responses)[number]}`
                    : a.status === "organizer"
                      ? "calendar.organizer"
                      : "calendar.pending",
                )}
              </span>
            </div>
          ))}
        </section>
      )}
      {event.messageId && (
        <CalendarSourceMail event={event} onError={onError} />
      )}
      <CalendarPreferences />
    </aside>
  );
}
