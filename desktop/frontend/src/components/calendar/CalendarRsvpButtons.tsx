import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { mailApi, parseBackendError } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { CalendarEvent } from "./calendarEvents";

export const responses = ["accepted", "tentative", "declined"] as const;

export function CalendarRsvpButtons({
  event,
  compact = false,
}: {
  event: CalendarEvent;
  compact?: boolean;
}) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const [pending, setPending] = useState<(typeof responses)[number]>();
  if (
    !event.messageId ||
    event.method !== "REQUEST" ||
    event.rsvp === "organizer"
  )
    return null;

  const activeRsvp = pending ?? event.rsvp;
  const labelFor = (status: (typeof responses)[number]) => {
    if (compact || activeRsvp !== status) {
      if (status === "accepted") return t("calendar.acceptShort");
      if (status === "declined") return t("calendar.declineShort");
      return t("calendar.tentative");
    }
    const prefix =
      status === "accepted" ? "✓ " : status === "declined" ? "× " : "● ";
    return `${prefix}${t(`calendar.${status}`)}`;
  };

  return (
    <div className={`cal-rsvp-grid ${compact ? "is-compact" : ""}`}>
      {responses.map((status) => {
        const active = activeRsvp === status;
        return (
          <Button
            variant="plain"
            key={status}
            disabled={Boolean(pending)}
            aria-pressed={active}
            data-rsvp={status}
            className={`cal-rsvp-btn ${active ? "is-active" : ""}`}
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
            {labelFor(status)}
          </Button>
        );
      })}
    </div>
  );
}
