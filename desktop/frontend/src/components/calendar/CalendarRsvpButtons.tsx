import { useState } from "react";
import { useI18n } from "../../i18n";
import { mailApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { CalendarEvent } from "./calendarEvents";

export const responses = ["accepted", "tentative", "declined"] as const;
export function CalendarRsvpButtons({ event }: { event: CalendarEvent }) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const [pending, setPending] = useState<(typeof responses)[number]>();
  if (
    !event.messageId ||
    event.method !== "REQUEST" ||
    event.rsvp === "organizer"
  )
    return null;
  return (
    <div className="cal-action-group">
      {responses.map((status) => (
        <button
          type="button"
          key={status}
          disabled={Boolean(pending)}
          aria-pressed={(pending ?? event.rsvp) === status}
          className={`btn btn-sm ${(pending ?? event.rsvp) === status ? "btn-primary" : "btn-secondary"}`}
          onClick={() => {
            setPending(status);
            void mailApi
              .respondMeetingInvite(event.messageId, status)
              .catch((err) =>
                toastStore.pushToast({
                  tone: "danger",
                  title: t("calendar.failed"),
                  detail: parseBackendError(err).message,
                }),
              )
              .finally(() => setPending(undefined));
          }}
        >
          {t(`calendar.${status}`)}
        </button>
      ))}
    </div>
  );
}
