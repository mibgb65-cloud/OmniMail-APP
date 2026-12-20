import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { ComposeDraftState } from "../../types/settings";
import { validateRecipientTokens } from "../../utils/replyTarget";
import { CalendarEventFields } from "../calendar/CalendarEventFields";
import { useCalendarConflictCheck } from "../calendar/useCalendarConflictCheck";
import "../calendar/calendar.css";
import "../calendar/calendar-cards.css";
import "../calendar/calendar-form.css";

export function composeRecipientOrCalendarIssue(draft: ComposeDraftState) {
  const toVal = validateRecipientTokens(draft.to);
  const ccVal = validateRecipientTokens(draft.cc);
  const bccVal = validateRecipientTokens(draft.bcc);
  const hasAnyToken =
    toVal.allTokens.length > 0 ||
    ccVal.allTokens.length > 0 ||
    bccVal.allTokens.length > 0;
  const hasInvalid =
    toVal.invalid.length > 0 ||
    ccVal.invalid.length > 0 ||
    bccVal.invalid.length > 0;
  const validTotal =
    toVal.valid.length + ccVal.valid.length + bccVal.valid.length;

  const invite = draft.calendarInvite;
  if (!invite?.enabled) {
    if (!hasAnyToken) return "toasts.addRecipientFirst";
    if (hasInvalid || validTotal === 0) {
      return "compose.invalidRecipientAddress";
    }
    return;
  }
  if (!invite.startAtMs || invite.endAtMs <= invite.startAtMs)
    return "calendar.invalidTime";
  if (toVal.allTokens.length === 0 && ccVal.allTokens.length === 0)
    return "calendar.missingTo";
  if (hasInvalid || toVal.valid.length + ccVal.valid.length === 0) {
    return "compose.invalidRecipientAddress";
  }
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
        <Button
          variant="plain"
          className="cal-compose-remove"
          onClick={() =>
            composeStore.updateDraft({ calendarInvite: undefined })
          }
        >
          {t("calendar.remove")} ×
        </Button>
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
