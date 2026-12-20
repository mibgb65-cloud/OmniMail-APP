import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MailItem } from "../../../types/mail";
import { AiScheduleSuggestionCard } from "../../calendar/AiScheduleSuggestionCard";
import { canExtractMailSchedule } from "../../calendar/calendarExtractBus";
import { MeetingInviteCard } from "./MeetingInviteCard";
import "../../calendar/calendar.css";
import "../../calendar/calendar-components.css";
import "../../calendar/calendar-cards.css";
import "../../calendar/calendar-form.css";
import "../../calendar/calendar-ai-extract.css";

export function ReaderCalendarCard({ mail }: { mail: MailItem }) {
  const { workspace, aiStore } = useApp();
  if (mail.meetingInvite) {
    return <MeetingInviteCard mailId={mail.id} invite={mail.meetingInvite} />;
  }
  if (
    !canExtractMailSchedule(
      mail,
      workspace.settings.aiEnabled,
      isWailsDesktop(),
      aiStore.isSensitiveBlocked(mail),
    )
  ) {
    return null;
  }
  return (
    <AiScheduleSuggestionCard
      mailId={mail.id}
      accountId={mail.accountId}
      showIdleTrigger={false}
    />
  );
}
