import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { AiScheduleSuggestionCard } from "../../calendar/AiScheduleSuggestionCard";
import { MeetingInviteCard } from "./MeetingInviteCard";
import "../../calendar/calendar.css";
import "../../calendar/calendar-cards.css";

export function ReaderCalendarCard({ mail }: { mail: MailItem }) {
  const { aiStore } = useApp();
  if (mail.meetingInvite) {
    return <MeetingInviteCard mailId={mail.id} invite={mail.meetingInvite} />;
  }
  if (
    aiStore.isSensitiveBlocked(mail) ||
    ["spam", "trash", "drafts"].includes(mail.folder) ||
    mail.attachments.some((a) => a.ext.toLowerCase() === "ics")
  )
    return null;
  return <AiScheduleSuggestionCard mailId={mail.id} />;
}
