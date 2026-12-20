import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { mailApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MeetingInvite } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { CalendarJoinActions } from "../../calendar/CalendarJoinActions";
import {
  InviteScheduleInfo,
  InviteDateLeaf,
  inviteTime,
} from "../../calendar/InviteScheduleInfo";
import { InviteDetails } from "./InviteDetails";
import "./meeting-invite.css";
import "../../calendar/calendar.css";
import "../../calendar/calendar-cards.css";

const states = ["accepted", "tentative", "declined"] as const;
const actionLabels = {
  accepted: "reader.icsAccept",
  tentative: "reader.icsTentative",
  declined: "reader.icsDecline",
} as const;
type ResponseStatus = (typeof states)[number];

export function MeetingInviteCard({
  mailId,
  invite,
}: {
  mailId: string;
  invite: MeetingInvite;
}) {
  const { t, lang } = useI18n();
  const { mailStore, toastStore } = useApp();
  const [pending, setPending] = useState<ResponseStatus>();
  const [optimistic, setOptimistic] = useState<{
    original: MeetingInvite;
    next: MeetingInvite;
  }>();
  const current = optimistic?.original === invite ? optimistic.next : invite;
  const cancelled = invite.method === "CANCEL";
  const conflict = invite.conflictStatus === "conflict";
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
          <InviteDateLeaf invite={invite} />
          <div className="ics-info">
            <strong>{invite.title}</strong>
            <div className="text-xs text-muted">
              {invite.prevDateTimeText && (
                <>
                  <span>
                    {t("calendar.previous")}: {invite.prevDateTimeText}
                  </span>{" "}
                  →{" "}
                </>
              )}
              {inviteTime(invite, lang, t("calendar.allDay"))}
            </div>
            <InviteScheduleInfo
              schedule={invite.schedule}
              startAtMs={invite.startAtMs}
              cancelled={cancelled}
            />
            {invite.locationText && (
              <div className="ics-location">
                <Icon name="mapPin" size={13} />
                {invite.locationText}
              </div>
            )}
          </div>
        </div>
        <span
          className="cal-inline-status"
          data-status={
            cancelled ? "cancelled" : conflict ? "conflict" : "accepted"
          }
          title={invite.conflictHint}
        >
          {t(
            cancelled
              ? "calendar.cancelled"
              : conflict
                ? "calendar.conflict"
                : "calendar.free",
          )}
        </span>
      </header>
      <footer className="cal-row">
        <div className="cal-action-group">
          {canRespond && invite.schedule?.frequency && (
            <span className="text-xs text-muted">
              {t("calendar.respondSeries")}
            </span>
          )}
          {canRespond && (
            <div className="ics-responses">
              {states.map((status) => (
                <Button
                  variant={
                    (pending ?? current.rsvp) === status
                      ? "default"
                      : "secondary"
                  }
                  size="sm"
                  key={status}
                  disabled={Boolean(pending) || current.rsvp === status}
                  aria-pressed={(pending ?? current.rsvp) === status}
                  onClick={() => respond(status)}
                >
                  {current.rsvp === status
                    ? t(`calendar.${status}`)
                    : t(actionLabels[status])}
                </Button>
              ))}
            </div>
          )}
        </div>
        <div className="cal-action-group">
          {!cancelled && (
            <CalendarJoinActions link={invite.meetingLink} onError={feedback} />
          )}
          <Button
            variant="secondary"
            size="sm"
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
          </Button>
        </div>
      </footer>
      <InviteDetails invite={current} />
    </section>
  );
}
