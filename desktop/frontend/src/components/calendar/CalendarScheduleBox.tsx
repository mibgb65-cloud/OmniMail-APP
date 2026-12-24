import type { ReactNode } from "react";
import { Button } from "../ui/button";
import { useI18n, type TranslationKey } from "../../i18n";
import type { ComposeCalendarInput } from "../../../bindings/omnimail/internal/mailproto/models";
import { Checkbox } from "../common/Checkbox";
import { DateTimePicker } from "../common/DateTimePicker";
import { Icon } from "../common/Icon";
import {
  applyEventStartChange,
  switchAllDay,
  utcOffsetLabels,
} from "./calendarDates";
import { parsePickerMs, pickerValueFromMs } from "./meetingPlatformDetect";

const DURATION_PRESETS: Array<readonly [number, TranslationKey]> = [
  [30, "calendar.duration30m"],
  [45, "calendar.duration45m"],
  [60, "calendar.duration1h"],
  [90, "calendar.duration90m"],
  [120, "calendar.duration2h"],
];

export type ScheduleHeader = {
  title: ReactNode;
  action: ReactNode;
  warning?: string;
};

export function CalendarScheduleBox({
  event,
  onChange,
  header,
}: {
  header?: ScheduleHeader;
  event: ComposeCalendarInput;
  onChange: (next: ComposeCalendarInput) => void;
}) {
  const { t } = useI18n();
  const allDay = Boolean(event.isAllDay);
  const spanMin = Math.round(
    ((event.endAtMs || 0) - (event.startAtMs || 0)) / 60000,
  );
  const invalidRange = Boolean(
    event.startAtMs && event.endAtMs <= event.startAtMs,
  );
  const offsetText = utcOffsetLabels(
    event.startAtMs ? new Date(event.startAtMs) : new Date(),
  ).utc;

  return (
    <div className="cal-field-wide cal-schedule-box">
      <div className="cal-schedule-head">
        {header?.title ?? (
          <span className="cal-schedule-heading">
            <Icon name="clock" size={13} />
            <span>{t("calendar.scheduleSection")}</span>
          </span>
        )}
        <div className="cal-schedule-meta">
          <span className="cal-zone-pill" title={t("calendar.zone")}>
            <Icon name="globe" size={12} />
            <span>
              {allDay
                ? `UTC · ${t("calendar.allDayZoneHint")}`
                : `${event.timezone} (${offsetText})`}
            </span>
          </span>
          <Checkbox
            size="sm"
            ariaLabel={t("calendar.allDay")}
            checked={allDay}
            onChange={(checked) => onChange(switchAllDay(event, checked))}
          >
            {t("calendar.allDay")}
          </Checkbox>
          {header?.action}
        </div>
      </div>
      {header?.warning && (
        <div className="cal-schedule-warning" role="status">
          <Icon name="alertCircle" size={15} />
          {header.warning}
        </div>
      )}

      <div className="cal-schedule-pickers">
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
                onChange={(raw) => {
                  const nextMs = parsePickerMs(raw, allDay);
                  onChange(
                    key === "startAtMs"
                      ? applyEventStartChange(event, nextMs)
                      : { ...event, endAtMs: nextMs },
                  );
                }}
              />
            </div>
          );
        })}
      </div>

      {!allDay && event.startAtMs > 0 && (
        <div className="cal-duration-bar">
          <span className="cal-duration-caption">
            {t("calendar.durationLabel")}
          </span>
          <div className="cal-duration-chips segmented">
            {DURATION_PRESETS.map(([mins, key]) => (
              <Button
                variant="plain"
                key={mins}
                aria-pressed={spanMin === mins}
                className="cal-duration-chip"
                onClick={() =>
                  onChange({
                    ...event,
                    endAtMs: event.startAtMs + mins * 60000,
                  })
                }
              >
                {t(key)}
              </Button>
            ))}
          </div>
          {invalidRange && !header?.warning && (
            <span className="cal-field-inline-error" role="alert">
              {t("calendar.invalidTime")}
            </span>
          )}
        </div>
      )}
    </div>
  );
}
