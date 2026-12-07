import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { ComposeDraftState } from "../../types/settings";
import { CalendarEventFields } from "../calendar/CalendarEventFields";
import { useCalendarConflictCheck } from "../calendar/useCalendarConflictCheck";
import "../calendar/calendar.css";
import "../calendar/calendar-cards.css";
import "../calendar/calendar-form.css";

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
  const conflict = useCalendarConflictCheck(event, Boolean(event?.enabled));
  if (!event?.enabled || !draft) return null;
  const issue =
    composeRecipientOrCalendarIssue(draft) ??
    (conflict !== undefined
      ? conflict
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
