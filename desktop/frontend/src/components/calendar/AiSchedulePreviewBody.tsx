import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { dateLeafParts, eventTime } from "./calendarDates";
import { detectMeetingPlatform } from "./meetingPlatformDetect";

export function AiScheduleLoadingCard() {
  const { t } = useI18n();
  return (
    <section
      className="cal-suggestion cal-suggestion-loading"
      role="status"
      aria-live="polite"
    >
      <div className="cal-ai-loading-row">
        <span className="cal-ai-spin" aria-hidden="true">
          <Icon name="sparkle" size={15} />
        </span>
        <div className="cal-ai-loading-copy">
          <strong>{t("calendar.extracting")}</strong>
          <span>{t("calendar.extractingDetail")}</span>
        </div>
      </div>
      <span className="cal-ai-shimmer-bar" aria-hidden="true" />
    </section>
  );
}

export function AiScheduleEmptyBar({
  onRetry,
  onDismiss,
}: {
  onRetry: () => void;
  onDismiss: () => void;
}) {
  const { t } = useI18n();
  return (
    <section className="cal-ai-empty-bar" role="status">
      <span className="cal-ai-empty-main">
        <Icon name="calendar" size={14} />
        <span>{t("calendar.noneFound")}</span>
      </span>
      <span className="cal-action-group">
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={onRetry}
        >
          {t("calendar.noneFoundRetry")}
        </button>
        <button
          type="button"
          className="icon-btn cal-ai-dismiss-icon"
          aria-label={t("calendar.dismiss")}
          onClick={onDismiss}
        >
          <Icon name="x" size={13} />
        </button>
      </span>
    </section>
  );
}

export function AiSchedulePreviewBody({
  event,
}: {
  event: ComposeCalendarInput;
}) {
  const { lang } = useI18n();
  const allDay = Boolean(event.isAllDay);
  const leaf = dateLeafParts(event.startAtMs, allDay, lang);
  const dateText = new Intl.DateTimeFormat(lang, {
    dateStyle: "medium",
    timeZone: allDay ? "UTC" : undefined,
  }).format(event.startAtMs);
  const timeText = eventTime(event.startAtMs, event.endAtMs, allDay, lang);
  const platformTag = detectMeetingPlatform(event.meetingLink, lang);

  return (
    <div className="cal-ai-preview">
      <div className="cal-date-leaf cal-date-leaf-ai" aria-hidden="true">
        <span className="cal-date-leaf-month">{leaf.month}</span>
        <strong className="cal-date-leaf-day">{leaf.day}</strong>
      </div>
      <div className="cal-ai-preview-meta">
        <strong className="cal-ai-preview-title">{event.title}</strong>
        <p className="cal-ai-preview-line">
          <Icon name="clock" size={12} />
          <span>{`${dateText} · ${timeText}`}</span>
        </p>
        {event.location && (
          <p className="cal-ai-preview-line">
            <Icon name="mapPin" size={12} />
            <span className="truncate">{event.location}</span>
          </p>
        )}
        {event.meetingLink && (
          <p className="cal-ai-preview-line">
            <Icon name="video" size={12} />
            {platformTag && (
              <em className="cal-link-platform-tag">{platformTag}</em>
            )}
            <span className="truncate">{event.meetingLink}</span>
          </p>
        )}
        {event.description && (
          <p className="cal-ai-preview-desc">{event.description}</p>
        )}
      </div>
    </div>
  );
}
