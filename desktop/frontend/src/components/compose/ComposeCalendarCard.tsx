import { Icon } from "../common/Icon";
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
import "./compose-invite.css";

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
  const issue = composeRecipientOrCalendarIssue(draft);
  return (
    <section
      className="cal-compose-card"
      aria-label={t("calendar.composeHeading")}
    >
      <CalendarEventFields
        event={event}
        showTitle={false}
        scheduleHeader={{
          warning: issue && t(issue),
          title: (
            <div className="cal-compose-heading">
              <strong title={t("calendar.composeHeading")}>
                <Icon name="calendar" size={16} />
                {t("calendar.invite")}
              </strong>
              {!issue && conflict !== undefined && (
                <span
                  className="cal-compose-status"
                  data-conflict={conflict}
                  role="status"
                >
                  <Icon
                    name={conflict ? "alertCircle" : "checkCircle"}
                    size={14}
                  />
                  {t(conflict ? "calendar.conflict" : "calendar.free")}
                </span>
              )}
            </div>
          ),
          action: (
            <Button
              variant="ghost"
              size="sm"
              className="cal-compose-remove"
              aria-label={t("calendar.removeInvite")}
              title={t("calendar.removeInvite")}
              onClick={() =>
                composeStore.updateDraft({ calendarInvite: undefined })
              }
            >
              <Icon name="x" size={14} />
              <span>{t("calendar.remove")}</span>
            </Button>
          ),
        }}
        onChange={(calendarInvite) =>
          composeStore.updateDraft({ calendarInvite })
        }
      />
    </section>
  );
}
