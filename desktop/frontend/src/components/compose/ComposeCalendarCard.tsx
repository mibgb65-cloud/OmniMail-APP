import { useEffect, useState } from "react";
import * as MailService from "../../../bindings/omnimail/services/mailservice";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import type { ComposeDraftState } from "../../types/settings";
import { CalendarEventFields } from "../calendar/CalendarEventFields";
import "../calendar/calendar.css";
import "../calendar/calendar-cards.css";

export function composeRecipientOrCalendarIssue(draft: ComposeDraftState) {
  const invite = draft.calendarInvite;
  if (!invite?.enabled) {
    if (!draft.to.length && !draft.cc.length && !draft.bcc.length)
      return "toasts.addRecipientFirst";
    return;
  }
  if (!invite.startAtMs || invite.endAtMs <= invite.startAtMs)
    return "calendar.invalidTime";
  if (!draft.to.length && !draft.cc.length) return "calendar.missingTo";
}

export function ComposeCalendarCard() {
  const { composeStore } = useApp();
  const { t } = useI18n();
  const draft = composeStore.draft;
  const event = draft?.calendarInvite;
  const start = event?.startAtMs ?? 0;
  const end = event?.endAtMs ?? 0;
  const allDay = Boolean(event?.isAllDay);
  const enabled = Boolean(event?.enabled);
  const [check, setCheck] = useState<{ key: string; conflict: boolean }>();
  const key = `${start}/${end}/${allDay}`;
  useEffect(() => {
    if (!enabled || !isWailsDesktop() || !start || end <= start) return;
    let active = true;
    const timer = setTimeout(() => {
      void MailService.ListCalendarEvents(start, end)
        .then((rows) => {
          if (active)
            setCheck({
              key,
              conflict: (rows ?? []).some(
                (row) =>
                  row.isAllDay === allDay &&
                  row.method !== "CANCEL" &&
                  ["accepted", "tentative", "organizer"].includes(row.rsvp),
              ),
            });
        })
        .catch(() => undefined);
    }, 250);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [start, end, allDay, key, enabled]);
  if (!event?.enabled || !draft) return null;
  const issue =
    composeRecipientOrCalendarIssue(draft) ??
    (check?.key === key
      ? check.conflict
        ? "calendar.conflict"
        : "calendar.free"
      : undefined);
  return (
    <section className="cal-compose-card">
      <header className="cal-row cal-compose-head">
        <strong>{t("calendar.composeHeading")}</strong>
        <button
          type="button"
          className="cal-compose-remove"
          onClick={() =>
            composeStore.updateDraft({ calendarInvite: undefined })
          }
        >
          {t("calendar.remove")} ×
        </button>
      </header>
      <CalendarEventFields
        event={event}
        showTitle={false}
        onChange={(calendarInvite) =>
          composeStore.updateDraft({ calendarInvite })
        }
      />
      {issue && (
        <div
          className="cal-compose-status"
          data-status={issue === "calendar.free" ? "accepted" : "conflict"}
          role="status"
        >
          <span>
            {issue === "calendar.free" ? "● " : "⚠ "}
            {t(issue)}
          </span>
          <code>RSVP=TRUE</code>
        </div>
      )}
    </section>
  );
}
