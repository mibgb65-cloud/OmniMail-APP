import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { Checkbox } from "../common/Checkbox";
import { inputDate, switchAllDay } from "./calendarDates";

export function CalendarEventFields({
  event,
  onChange,
  showTitle = true,
}: {
  event: ComposeCalendarInput;
  onChange: (next: ComposeCalendarInput) => void;
  showTitle?: boolean;
}) {
  const { t } = useI18n();
  const allDay = Boolean(event.isAllDay);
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
      {(["startAtMs", "endAtMs"] as const).map((key) => (
        <label key={key}>
          {t(key === "startAtMs" ? "calendar.start" : "calendar.end")}
          <input
            type={allDay ? "date" : "datetime-local"}
            value={inputDate(event[key], allDay)}
            onChange={(e) =>
              onChange({ ...event, [key]: Date.parse(e.target.value) || 0 })
            }
          />
        </label>
      ))}
      <label>
        {t("calendar.zone")}
        <span className="cal-zone">{allDay ? "—" : event.timezone}</span>
      </label>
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
        {t("calendar.link")}
        <input
          type="url"
          maxLength={2048}
          value={event.meetingLink ?? ""}
          onChange={(e) => onChange({ ...event, meetingLink: e.target.value })}
        />
      </label>
      <label className="cal-field-wide">
        {t("calendar.description")}
        <textarea
          rows={2}
          maxLength={3000}
          value={event.description ?? ""}
          onChange={(e) => onChange({ ...event, description: e.target.value })}
        />
      </label>
    </div>
  );
}
