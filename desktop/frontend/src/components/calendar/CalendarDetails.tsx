import { AddEventToConversation } from "../ai/references/AddToConversation";
import { TodoCheck } from "../todo/TodoCheck";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { mailApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { CalendarAttendeesSection } from "./CalendarAttendeesSection";
import { CalendarJoinActions } from "./CalendarJoinActions";
import { InviteScheduleInfo } from "./InviteScheduleInfo";
import { CalendarPreferences } from "./CalendarPreferences";
import { CalendarRsvpButtons } from "./CalendarRsvpButtons";
import { CalendarSourceMail } from "./CalendarSourceMail";
import { dateLeafParts, eventTime } from "./calendarDates";
import type { CalendarEvent } from "./calendarEvents";
import "./calendar-details.css";

export function CalendarDetails({
  event,
  canCreateLocal,
  onCreateLocal,
}: {
  event?: CalendarEvent;
  canCreateLocal?: boolean;
  onCreateLocal?: () => void;
}) {
  const { lang, t } = useI18n();
  const { workspace, toastStore } = useApp();
  const onError = (error: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: t("calendar.failed"),
      detail: parseBackendError(error).message,
    });

  if (!event) {
    return (
      <aside className="panel-card cal-details sheet-pane sheet-divider-start">
        <header className="cal-row cal-details-head">
          <h2>{t("calendar.details")}</h2>
        </header>
        <div className="cal-details-empty">
          <div className="cal-empty-glyph" aria-hidden="true">
            <Icon name="calendar" size={22} />
          </div>
          <strong>{t("calendar.pickEvent")}</strong>
          <p>{t("calendar.pickEventSub")}</p>
          {canCreateLocal && onCreateLocal && (
            <Button variant="secondary" size="sm" onClick={onCreateLocal}>
              <Icon name="plus" size={13} />
              <span>{t("calendar.newNote")}</span>
            </Button>
          )}
        </div>
        <CalendarPreferences />
      </aside>
    );
  }

  const dateFmt = new Intl.DateTimeFormat(lang, {
    dateStyle: "medium",
    timeZone: event.isAllDay ? "UTC" : undefined,
  });
  const leaf = dateLeafParts(event.startAtMs, event.isAllDay, lang);
  const timeText = (start: number, end: number) => {
    const range = eventTime(start, end, event.isAllDay, lang);
    if (event.isAllDay) return range + " · " + t("calendar.allDay");
    return dateFmt.format(start) + " · " + range;
  };
  const accountEmail =
    workspace.accounts.find((a) => a.id === event.accountId)?.email ?? "";
  const canRsvp =
    Boolean(event.messageId) &&
    event.method === "REQUEST" &&
    event.rsvp !== "organizer";
  const badgeText =
    event.method === "CANCEL"
      ? t("calendar.cancelled")
      : event.source === "ai_extracted" || event.source === "agent"
        ? "AI"
        : event.source === "manual"
          ? t("calendar.manualSource")
          : event.prevStartAtMs > 0
            ? t("calendar.rescheduled")
            : t("calendar.todoMeeting");

  return (
    <aside className="panel-card cal-details sheet-pane sheet-divider-start">
      <header className="cal-row cal-details-head">
        <h2>{t("calendar.details")}</h2>
        <span
          className="cal-seq-badge"
          data-status={event.method === "CANCEL" ? "cancelled" : "ics"}
        >
          {badgeText}
        </span>
      </header>

      <FadeScroll className="cal-details-scroll" label={t("calendar.details")}>
        <section className="cal-detail-card">
          <div className="cal-detail-hero">
            <div className="cal-date-leaf" aria-hidden="true">
              <span className="cal-date-leaf-month">{leaf.month}</span>
              <strong className="cal-date-leaf-day">{leaf.day}</strong>
            </div>
            <div className="cal-detail-meta">
              <h3>{event.title}</h3>
              <TodoCheck
                key={JSON.stringify([event.accountId, event.uid])}
                event={event}
                withLabel
              />
              <p>{timeText(event.startAtMs, event.endAtMs)}</p>
              <InviteScheduleInfo
                schedule={event.schedule}
                startAtMs={event.startAtMs}
                cancelled={event.method === "CANCEL"}
              />
              {event.location && <p>{event.location}</p>}
              {event.prevStartAtMs > 0 && (
                <p className="cal-rescheduled-line">
                  {t("calendar.previous")}:{" "}
                  {timeText(event.prevStartAtMs, event.prevEndAtMs)}
                </p>
              )}
            </div>
          </div>

          {event.conflict && (
            <div className="cal-conflict-banner">
              ⚠ {t("calendar.conflict")}
            </div>
          )}

          {(event.meetingLink ||
            (event.messageId && event.source !== "ai_extracted")) && (
            <div className="cal-action-group cal-hero-actions">
              <AddEventToConversation event={event} />
              {event.method !== "CANCEL" && (
                <CalendarJoinActions
                  link={event.meetingLink}
                  onError={onError}
                  primary
                />
              )}
              {event.messageId && event.source !== "ai_extracted" && (
                <Button
                  variant="secondary"
                  size="sm"
                  aria-label={t("calendar.export")}
                  title={t("calendar.export")}
                  onClick={() => {
                    void mailApi
                      .exportMeetingICS(event.messageId)
                      .catch(onError);
                  }}
                >
                  {t("calendar.icsShort")}
                </Button>
              )}
            </div>
          )}
        </section>

        {canRsvp && (
          <section className="cal-rsvp-section">
            <div className="cal-row cal-section-head">
              <strong>
                {t(
                  event.schedule?.frequency
                    ? "calendar.respondSeries"
                    : "calendar.rsvpHeading",
                )}
              </strong>
              {accountEmail && (
                <code className="truncate" title={accountEmail}>
                  {accountEmail}
                </code>
              )}
            </div>
            <CalendarRsvpButtons key={event.messageId} event={event} />
          </section>
        )}

        {event.description && (
          <p className="cal-detail-card cal-description">{event.description}</p>
        )}

        <CalendarAttendeesSection attendees={event.attendees ?? []} />

        {event.messageId && (
          <CalendarSourceMail event={event} onError={onError} />
        )}
      </FadeScroll>

      <CalendarPreferences />
    </aside>
  );
}
