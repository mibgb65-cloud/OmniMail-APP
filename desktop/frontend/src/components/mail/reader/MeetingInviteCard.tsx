import { useState } from "react";
import { useI18n } from "../../../i18n";
import { mailApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MeetingInvite } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { CalendarJoinActions } from "../../calendar/CalendarJoinActions";
import "../../calendar/calendar.css";
import "../../calendar/calendar-cards.css";

const states = ["accepted", "tentative", "declined"] as const;
type ResponseStatus = (typeof states)[number];

export function MeetingInviteCard({
  mailId,
  invite,
}: {
  mailId: string;
  invite: MeetingInvite;
}) {
  const { t, formatTime } = useI18n();
  const { mailStore, toastStore } = useApp();
  const [pending, setPending] = useState<ResponseStatus>();
  const [optimistic, setOptimistic] = useState<{
    original: MeetingInvite;
    next: MeetingInvite;
  }>();
  const current = optimistic?.original === invite ? optimistic.next : invite;
  const cancelled = invite.method === "CANCEL";
  const canRespond =
    (!invite.method || invite.method === "REQUEST") &&
    invite.rsvp !== "organizer";
  const feedback = (err: unknown) =>
    toastStore.pushToast({
      tone: "danger",
      title: t("calendar.failed"),
      detail: parseBackendError(err).message,
    });

  const respond = (next: ResponseStatus) => {
    if (!isWailsDesktop()) {
      setOptimistic({ original: invite, next: { ...current, rsvp: next } });
      return;
    }
    setPending(next);
    void mailApi
      .respondMeetingInvite(mailId, next)
      .then((updated) => {
        setOptimistic({ original: invite, next: updated });
        mailStore.updateMail(mailId, {
          meetingInvite: updated,
          statusBadge: t("reader.icsBadgePrefix", {
            label: t(`calendar.${next}`),
          }),
        });
        toastStore.pushToast({
          tone: "success",
          title: t("toasts.meetingRsvpSynced", {
            label: t(`calendar.${next}`),
          }),
        });
      })
      .catch(feedback)
      .finally(() => setPending(undefined));
  };

  return (
    <section
      className="ics-card"
      data-status={cancelled ? "cancelled" : undefined}
      aria-label={t("calendar.invite")}
    >
      <header className="cal-row">
        <div className="row" style={{ gap: 10, minWidth: 0 }}>
          {invite.dayNumber && (
            <div className="ics-cal-box">
              <div className="ics-cal-month">
                {formatTime(invite.monthLabel)}
              </div>
              <div className="ics-cal-day">{invite.dayNumber}</div>
            </div>
          )}
          <div>
            <strong>
              {cancelled && `[${t("calendar.cancelled")}] `}
              {invite.title}
            </strong>
            <div className="text-xs text-muted">
              {invite.prevDateTimeText && (
                <>
                  <span>
                    {t("calendar.previous")}: {invite.prevDateTimeText}
                  </span>{" "}
                  →{" "}
                </>
              )}
              {invite.dateTimeText}
            </div>
            {invite.locationText && (
              <div className="text-xs text-muted">{invite.locationText}</div>
            )}
          </div>
        </div>
        <span
          className="cal-inline-status"
          data-status={
            cancelled
              ? "cancelled"
              : invite.conflictStatus === "conflict"
                ? "conflict"
                : "accepted"
          }
          title={invite.conflictHint}
        >
          {t(
            cancelled
              ? "calendar.cancelled"
              : invite.conflictStatus === "conflict"
                ? "calendar.conflict"
                : "calendar.free",
          )}
        </span>
      </header>
      {invite.description && (
        <div className="cal-description text-xs text-muted">
          {invite.description}
        </div>
      )}
      <div className="cal-action-group">
        {(current.attendees ?? []).map((a, i) => (
          <span
            key={`${a.email ?? a.name}/${i}`}
            className="cal-inline-status"
            data-status={a.status}
            title={a.email}
          >
            <strong>{a.name}</strong> · {t(`calendar.${a.status}`)}
          </span>
        ))}
      </div>
      <footer className="cal-row">
        <div className="cal-action-group">
          {canRespond &&
            states.map((status) => (
              <button
                type="button"
                key={status}
                disabled={Boolean(pending)}
                aria-pressed={(pending ?? current.rsvp) === status}
                className={`btn btn-sm ${(pending ?? current.rsvp) === status ? "btn-primary" : "btn-secondary"}`}
                onClick={() => respond(status)}
              >
                {t(`calendar.${status}`)}
              </button>
            ))}
        </div>
        <div className="cal-action-group">
          {!cancelled && (
            <CalendarJoinActions link={invite.meetingLink} onError={feedback} />
          )}
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={() => {
              void mailApi
                .exportMeetingICS(mailId)
                .then((path) => {
                  if (path)
                    toastStore.pushToast({
                      tone: "info",
                      title: t("toasts.exportedIcsTitle"),
                      detail: path,
                    });
                })
                .catch(feedback);
            }}
          >
            <Icon name="download" size={13} /> {t("calendar.export")}
          </button>
        </div>
      </footer>
    </section>
  );
}
