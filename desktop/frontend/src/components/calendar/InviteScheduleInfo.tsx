import type { InviteSchedule } from "../../../bindings/omnimail/internal/mailproto/models";
import { formatMonthName, useI18n } from "../../i18n";
import type { MeetingInvite } from "../../types/mail";
import { Icon } from "../common/Icon";
import { eventTime } from "./calendarDates";

export function InviteDateLeaf({ invite }: { invite: MeetingInvite }) {
  const { lang } = useI18n();
  const month = Number.parseInt(invite.monthLabel, 10);
  if (!invite.dayNumber) return null;
  return (
    <div className="ics-cal-box">
      <div className="ics-cal-month">
        {lang === "en-US" && month >= 1 && month <= 12
          ? formatMonthName(month - 1, lang)
          : invite.monthLabel}
      </div>
      <div className="ics-cal-day">{invite.dayNumber}</div>
    </div>
  );
}

export function inviteTime(
  invite: MeetingInvite,
  lang: string,
  allDay: string,
) {
  const { startAtMs, endAtMs } = invite;
  if (!invite.isAllDay || !startAtMs || !endAtMs) return invite.dateTimeText;
  const weekday = new Intl.DateTimeFormat(lang, {
    timeZone: "UTC",
    weekday: "short",
  }).format(startAtMs);
  const days = eventTime(startAtMs, endAtMs, true, lang);
  return endAtMs - startAtMs === 86400000
    ? [days, weekday, allDay].join(" ")
    : [days, allDay].join(" ");
}

const labels = {
  DAILY: ["calendar.daily", "calendar.everyDays"],
  WEEKLY: ["calendar.weekly", "calendar.everyWeeks"],
  MONTHLY: ["calendar.monthly", "calendar.everyMonths"],
  YEARLY: ["calendar.yearly", "calendar.everyYears"],
} as const;

function untilDate(iso: string, startAtMs: number | undefined, lang: string) {
  const date = new Date(iso);
  if (!Number.isFinite(date.getTime())) return iso;
  const year = date.getUTCFullYear();
  const showYear = !startAtMs || new Date(startAtMs).getUTCFullYear() !== year;
  if (lang === "zh-CN") {
    const prefix = showYear ? `${year} 年 ` : "";
    return `${prefix}${date.getUTCMonth() + 1} 月 ${date.getUTCDate()} 日`;
  }
  return new Intl.DateTimeFormat(lang, {
    timeZone: "UTC",
    year: showYear ? "numeric" : undefined,
    month: "short",
    day: "numeric",
  }).format(date);
}

export function InviteScheduleInfo({
  schedule,
  startAtMs,
  cancelled,
}: {
  schedule?: InviteSchedule | null;
  startAtMs?: number;
  cancelled: boolean;
}) {
  const { t, lang } = useI18n();
  if (!schedule) return null;
  const { frequency, interval = 1, until, count, reminderMinutes } = schedule;
  const label = labels[frequency as keyof typeof labels];
  let repeat = "";
  if (label) {
    repeat = interval > 1 ? t(label[1], { count: interval }) : t(label[0]);
    if (until) {
      repeat = t("calendar.repeatUntil", {
        repeat,
        date: untilDate(until, startAtMs, lang),
      });
    } else if (count) {
      repeat = t("calendar.repeatCount", { repeat, count });
    }
  }
  const alarm =
    !cancelled && reminderMinutes
      ? t("calendar.alarmBefore", {
          duration:
            reminderMinutes % 60 === 0
              ? t("calendar.durationCustomHours", {
                  hours: reminderMinutes / 60,
                })
              : t("calendar.durationCustomMinutes", {
                  minutes: reminderMinutes,
                }),
        })
      : "";
  if (!repeat && !alarm) return null;
  return (
    <div className="ics-schedule text-xs text-muted">
      {repeat && (
        <span>
          <Icon name="calendar" size={13} />
          {repeat}
        </span>
      )}
      {alarm && (
        <span>
          <Icon name="bell" size={13} />
          {alarm}
        </span>
      )}
    </div>
  );
}
