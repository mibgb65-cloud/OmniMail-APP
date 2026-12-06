import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { Checkbox } from "../common/Checkbox";
import { DateTimePicker } from "../common/DateTimePicker";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";
import { switchAllDay } from "./calendarDates";
import {
  detectMeetingPlatform,
  parsePickerMs,
  pickerValueFromMs,
} from "./meetingPlatformDetect";

export function CalendarEventFields({
  event,
  onChange,
  showTitle = true,
}: {
  event: ComposeCalendarInput;
  onChange: (next: ComposeCalendarInput) => void;
  showTitle?: boolean;
}) {
  const { lang, t } = useI18n();
  const allDay = Boolean(event.isAllDay);
  const platformTag = detectMeetingPlatform(event.meetingLink, lang);

  return (
    <div className="cal-fields">
      {showTitle && (
        <label className="cal-field-wide">
          {t("calendar.title")}
          <input
            maxLength={160}
            value={event.title ?? ""}
            onChange={(e) => onChange({ ...event, title: e.target.value })}
          />
        </label>
      )}
      {(["startAtMs", "endAtMs"] as const).map((key) => {
        const labelText = t(
          key === "startAtMs" ? "calendar.start" : "calendar.end",
        );
        return (
          <div key={key} className="cal-field-group">
            <span className="cal-field-label">{labelText}</span>
            <DateTimePicker
              mode={allDay ? "date" : "datetime"}
              ariaLabel={labelText}
              value={pickerValueFromMs(event[key], allDay)}
              onChange={(raw) =>
                onChange({ ...event, [key]: parsePickerMs(raw, allDay) })
              }
            />
          </div>
        );
      })}
      <div className="cal-field-group">
        <span className="cal-field-label">{t("calendar.zone")}</span>
        <span className="cal-zone">{allDay ? "UTC" : event.timezone}</span>
      </div>
      <div className="cal-check">
        <Checkbox
          ariaLabel={t("calendar.allDay")}
          checked={allDay}
          onChange={(checked) => onChange(switchAllDay(event, checked))}
        >
          {t("calendar.allDay")}
        </Checkbox>
      </div>
      <label>
        {t("calendar.location")}
        <input
          maxLength={300}
          value={event.location ?? ""}
          onChange={(e) => onChange({ ...event, location: e.target.value })}
        />
      </label>
      <label>
        <span className="cal-row">
          <span>{t("calendar.link")}</span>
          {platformTag && (
            <em className="cal-link-platform-tag">{platformTag}</em>
          )}
        </span>
        <input
          type="url"
          maxLength={2048}
          value={event.meetingLink ?? ""}
          onChange={(e) => onChange({ ...event, meetingLink: e.target.value })}
        />
      </label>
      <label className="cal-field-wide">
        {t("calendar.description")}
        <FadeTextarea
          rows={2}
          maxLength={3000}
          value={event.description ?? ""}
          onChange={(e) => onChange({ ...event, description: e.target.value })}
        />
      </label>
    </div>
  );
}
