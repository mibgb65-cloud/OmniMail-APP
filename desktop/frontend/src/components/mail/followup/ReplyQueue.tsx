import { useI18n } from "../../../i18n";
import type { Reminder } from "../../../../bindings/omnimail/internal/followup/models";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { reminderTime } from "./ReplyReminderButton";

export function useWeekReplies(
  start: Date,
  end: Date,
  today: Date,
  query: string,
) {
  const { replyReminders } = useApp();
  const term = query.trim().toLowerCase();
  const current = start <= today && today < end;
  return (replyReminders?.items ?? []).filter(
    (item) =>
      item.dueAt < end.getTime() &&
      (current || item.dueAt >= start.getTime()) &&
      [item.subject, item.sender].some((value) =>
        value.toLowerCase().includes(term),
      ),
  );
}

export function ReplyQueue({ rows }: { rows: Reminder[] }) {
  const { t, lang } = useI18n();
  const { replyReminders, workspace } = useApp();
  if (!replyReminders) return null;
  if (replyReminders.failed) {
    return (
      <div role="alert" className="reply-queue">
        {t("mailWorkflow.loadFailed")}
        <Button
          variant="ghost"
          size="sm"
          onClick={() => void replyReminders.refresh()}
        >
          {t("common.retry")}
        </Button>
      </div>
    );
  }
  if (!rows.length) return null;
  const now = new Date().getTime();
  return (
    <section className="reply-queue">
      <strong>
        <Icon name="bell" size={15} />
        {t("mailWorkflow.needReply")} · {rows.length}
      </strong>
      {rows.map((item) => (
        <div key={item.mailId} data-overdue={item.dueAt <= now}>
          <Button variant="plain" onClick={() => replyReminders.open(item)}>
            <span className="truncate">
              {item.subject || t("common.noSubject")}
            </span>
            <span className="text-xs text-muted truncate">{item.sender}</span>
          </Button>
          <Button
            variant="ghost"
            size="sm"
            aria-label={t("mailWorkflow.change") + " · " + item.subject}
            onClick={() =>
              workspace.setOverlay({
                type: "reply-reminder",
                mail: {
                  id: item.mailId,
                  accountId: item.accountId,
                  subject: item.subject,
                  senderName: item.sender,
                  senderEmail: "",
                },
              })
            }
          >
            {item.dueAt <= now && <span>{t("mailWorkflow.overdue")}</span>}
            {reminderTime(item.dueAt, lang)}
            <Icon name="chevronDown" size={12} />
          </Button>
        </div>
      ))}
    </section>
  );
}
