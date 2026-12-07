import { useEffect, useRef } from "react";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";
import { CalendarScheduleBox } from "./CalendarScheduleBox";
import { detectMeetingPlatform } from "./meetingPlatformDetect";

export function CalendarEventFields({
  event,
  onChange,
  showTitle = true,
  autoFocusTitle = false,
  onSubmitTitle,
}: {
  event: ComposeCalendarInput;
  onChange: (next: ComposeCalendarInput) => void;
  showTitle?: boolean;
  autoFocusTitle?: boolean;
  onSubmitTitle?: () => void;
}) {
  const { lang, t } = useI18n();
  const titleRef = useRef<HTMLInputElement | null>(null);
  const platformTag = detectMeetingPlatform(event.meetingLink, lang);

  useEffect(() => {
    if (autoFocusTitle && showTitle) {
      titleRef.current?.focus({ preventScroll: true });
    }
  }, [autoFocusTitle, showTitle]);

  return (
    <div className="cal-fields">
      {showTitle && (
        <label className="cal-field-wide cal-title-field">
          <span className="cal-field-label">
            {t("calendar.title")}
            <abbr className="cal-required-mark" aria-hidden="true">
              *
            </abbr>
          </span>
          <input
            ref={titleRef}
            className="cal-title-input"
            maxLength={160}
            value={event.title ?? ""}
            placeholder={t("calendar.titlePlaceholder")}
            onChange={(e) => onChange({ ...event, title: e.target.value })}
            onKeyDown={(e) => {
              if (
                e.key === "Enter" &&
                !e.nativeEvent.isComposing &&
                onSubmitTitle
              ) {
                e.preventDefault();
                onSubmitTitle();
              }
            }}
          />
        </label>
      )}

      <CalendarScheduleBox event={event} onChange={onChange} />

      <label>
        <span className="cal-field-label">{t("calendar.location")}</span>
        <span className="cal-input-affix">
          <Icon name="mapPin" size={14} className="cal-input-icon" />
          <input
            maxLength={300}
            value={event.location ?? ""}
            placeholder={t("calendar.locationPlaceholder")}
            onChange={(e) => onChange({ ...event, location: e.target.value })}
          />
        </span>
      </label>

      <label>
        <span className="cal-row">
          <span className="cal-field-label">{t("calendar.link")}</span>
          {platformTag && (
            <em className="cal-link-platform-tag">{platformTag}</em>
          )}
        </span>
        <span className="cal-input-affix">
          <Icon name="video" size={14} className="cal-input-icon" />
          <input
            type="url"
            maxLength={2048}
            value={event.meetingLink ?? ""}
            placeholder={t("calendar.linkPlaceholder")}
            onChange={(e) =>
              onChange({ ...event, meetingLink: e.target.value })
            }
          />
        </span>
      </label>

      <label className="cal-field-wide">
        <span className="cal-field-label">{t("calendar.description")}</span>
        <FadeTextarea
          rows={3}
          maxLength={3000}
          value={event.description ?? ""}
          placeholder={t("calendar.descriptionPlaceholder")}
          onChange={(e) => onChange({ ...event, description: e.target.value })}
        />
      </label>
    </div>
  );
}
