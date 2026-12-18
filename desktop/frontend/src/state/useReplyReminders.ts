import {
  useCallback,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
} from "react";
import { Events } from "@wailsio/runtime";
import type {
  Due,
  Reminder,
} from "../../bindings/omnimail/internal/followup/models";
import {
  ClaimReplyReminderNotice,
  ListReplyReminders,
  SetReplyReminder,
} from "../../bindings/omnimail/services/mailservice";
import { useI18n } from "../i18n";
import { isWailsDesktop } from "./storageHelpers";
import type { useToasts } from "./useToasts";
import type { useNotificationMailBridge } from "./useNotificationMailBridge";
import type { MailItem } from "../types/mail";
import {
  setCalendarSearch,
  setSelectedCalendarDate,
} from "../components/calendar/calendarNavigation";

export type ReplyTarget = Pick<
  MailItem,
  "id" | "accountId" | "subject" | "senderName" | "senderEmail"
>;
export function useReplyReminders(
  profile: string,
  tick: number,
  pushToast: ReturnType<typeof useToasts>["pushToast"],
  openMail: ReturnType<typeof useNotificationMailBridge>["onOpenNotification"],
  showTodo: () => void,
) {
  const { t } = useI18n();
  const [data, setData] = useState<{ profile: string; items: Reminder[] }>();
  const [failed, setFailed] = useState(false);
  const [queueRevision, setQueueRevision] = useState(0);
  const ticket = useRef(0);
  const currentProfile = useRef("");
  const refresh = useCallback(() => {
    if (!isWailsDesktop() || !profile || currentProfile.current !== profile)
      return;
    const id = ++ticket.current;
    return ListReplyReminders(profile)
      .then((items) => {
        if (id !== ticket.current || currentProfile.current !== profile) return;
        setData({ profile, items: items ?? [] });
        setFailed(false);
      })
      .catch(() => {
        if (id === ticket.current && currentProfile.current === profile)
          setFailed(true);
      });
  }, [profile]);
  const notify = useEffectEvent((event: Due) => {
    if (
      !event.count ||
      event.profileId !== profile ||
      currentProfile.current !== profile
    )
      return;
    pushToast(
      {
        tone: "info",
        title:
          event.count > 1
            ? t("mailWorkflow.dueCount", { count: event.count })
            : t("mailWorkflow.due"),
        actionLabel: t(
          event.count > 1 ? "mailWorkflow.viewAll" : "mailWorkflow.view",
        ),
        onAction: () => {
          if (currentProfile.current !== profile) return;
          if (event.count === 1) return openMail(event);
          setCalendarSearch(profile, "");
          setSelectedCalendarDate(profile, new Date());
          setQueueRevision((value) => value + 1);
          showTodo();
        },
      },
      9000,
    );
  });
  useEffect(() => {
    if (!profile || !isWailsDesktop()) return;
    currentProfile.current = profile;
    const off = Events.On("omnimail:mail:reply-reminder", (event) => {
      if ((event.data as Due).profileId === profile) void refresh();
    });
    void refresh();
    return () => {
      currentProfile.current = "";
      off();
    };
  }, [profile, refresh]);
  // 启动时后台可能已发出首个事件。列表就绪后从当前空间领取尚未展示的提醒。
  useEffect(() => {
    if (!isWailsDesktop() || !profile || data?.profile !== profile) return;
    const now = Date.now();
    if (!data.items.some((item) => item.dueAt <= now)) return;
    void ClaimReplyReminderNotice(profile)
      .then((event) => notify(event))
      .catch(() => {
        if (currentProfile.current === profile) setFailed(true);
      });
  }, [data, profile]);
  const items = data?.profile === profile ? data.items : [];
  useEffect(() => {
    if (!tick || !items.length) return;
    const timer = window.setTimeout(() => void refresh(), 350);
    return () => window.clearTimeout(timer);
  }, [tick, items.length, refresh]);
  async function save(mail: ReplyTarget, days: number) {
    if (isWailsDesktop()) {
      await SetReplyReminder(profile, mail.accountId, mail.id, days);
      await refresh();
      return;
    }
    const due = new Date();
    due.setDate(due.getDate() + days);
    const next = items.filter((item) => item.mailId !== mail.id);
    if (days)
      next.push({
        mailId: mail.id,
        accountId: mail.accountId,
        subject: mail.subject,
        sender: mail.senderName || mail.senderEmail,
        days,
        dueAt: due.getTime(),
      });
    setData({ profile, items: next.sort((a, b) => a.dueAt - b.dueAt) });
  }
  return {
    items,
    queueRevision,
    save,
    refresh,
    failed,
    open: (item: Reminder) =>
      openMail({
        profileId: profile,
        mailId: item.mailId,
        accountId: item.accountId,
      }),
  };
}
