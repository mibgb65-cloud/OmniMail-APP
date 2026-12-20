import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import "./reminder.css";

export function reminderTime(ms: number, lang: string) {
  const date = new Date(ms);
  return date.toLocaleString(lang, {
    year:
      date.getFullYear() === new Date().getFullYear() ? undefined : "numeric",
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  });
}

export function ReplyReminderButton({ mail }: { mail: MailItem }) {
  const { t, lang } = useI18n();
  const { workspace, replyReminders } = useApp();
  const { id, accountId, subject, senderName, senderEmail } = mail;
  const entry = replyReminders?.items.find((r) => r.mailId === id);
  if (
    !replyReminders ||
    ["drafts", "outbox", "scheduled", "sent", "trash", "spam"].includes(
      mail.folder,
    ) ||
    id.startsWith("outmsg-")
  )
    return null;
  const label = t("mailWorkflow.reminder");
  const current = entry ? reminderTime(entry.dueAt, lang) : "";
  const overdue = entry && entry.dueAt <= new Date().getTime();
  const title = entry
    ? (overdue ? t("mailWorkflow.due") : label) + " · " + current
    : label;
  return (
    <Button
      variant="plain"
      className="reminder-button"
      aria-label={title}
      title={title}
      data-active={Boolean(entry)}
      data-overdue={Boolean(overdue)}
      onClick={() =>
        workspace.setOverlay({
          type: "reply-reminder",
          mail: { id, accountId, subject, senderName, senderEmail },
        })
      }
    >
      <Icon name="bell" size={14} />
      <span>{overdue ? t("mailWorkflow.overdue") : current || label}</span>
    </Button>
  );
}
