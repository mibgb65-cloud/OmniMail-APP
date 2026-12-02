import { useMemo, useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import { DateTimePicker } from "../../common/DateTimePicker";
import { Icon } from "../../common/Icon";

function formatLocalMinute(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function ChatSchedulePopover() {
  const { t } = useI18n();
  const chat = useChatView();

  const presets = useMemo(() => {
    const now = new Date();
    const tmrAm = new Date(now);
    tmrAm.setDate(now.getDate() + 1);
    tmrAm.setHours(9, 0, 0, 0);

    const tmrPm = new Date(now);
    tmrPm.setDate(now.getDate() + 1);
    tmrPm.setHours(14, 0, 0, 0);

    const nextMon = new Date(now);
    const daysUntilMon = (8 - now.getDay()) % 7 || 7;
    nextMon.setDate(now.getDate() + daysUntilMon);
    nextMon.setHours(9, 0, 0, 0);

    return [
      {
        id: "tmr-am",
        label: t("compose.presetTomorrowMorning"),
        value: formatLocalMinute(tmrAm),
      },
      {
        id: "tmr-pm",
        label: t("compose.presetTomorrowAfternoon"),
        value: formatLocalMinute(tmrPm),
      },
      {
        id: "mon-am",
        label: t("compose.presetNextMonMorning"),
        value: formatLocalMinute(nextMon),
      },
    ];
  }, [t]);

  const [customTime, setCustomTime] = useState(
    chat.capsuleSchedule?.text || presets[0].value,
  );

  if (!chat.scheduleOpen) return null;

  return (
    <div
      className="chat-schedule-popover"
      role="region"
      aria-label={t("chat.scheduleTip")}
    >
      <div className="chat-schedule-presets">
        {presets.map((p) => (
          <button
            key={p.id}
            type="button"
            className="chat-schedule-preset-btn"
            onClick={() => chat.applyCapsuleSchedule(p.value)}
          >
            <Icon name="clock" size={12} />
            <span>{p.label}</span>
            <span className="chat-capsule-att-size">{p.value.slice(5)}</span>
          </button>
        ))}
      </div>

      <div className="chat-schedule-custom-row">
        <DateTimePicker
          value={customTime}
          onChange={setCustomTime}
          ariaLabel={t("compose.customScheduleAria")}
        />
        <div className="row" style={{ gap: 6 }}>
          <button
            type="button"
            className="chat-meta-pill-btn"
            onClick={() => chat.setScheduleOpen(false)}
          >
            {t("common.cancel")}
          </button>
          <button
            type="button"
            className="btn btn-sm btn-primary"
            onClick={() => chat.applyCapsuleSchedule(customTime)}
          >
            {t("chat.scheduleConfirmBtn")}
          </button>
        </div>
      </div>
    </div>
  );
}
