import { Button } from "../ui/button";
import { Label } from "../ui/label";
import { useMemo, useState } from "react";
import { useI18n, type TranslationKey } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { DateTimePicker } from "../common/DateTimePicker";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { useDraftSchedule } from "./useDraftSchedule";
import "./schedule-send.css";

function formatLocalMinute(d: Date): string {
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function buildSchedulePresets(t: (key: TranslationKey) => string) {
  const now = new Date();
  const tmrMorning = new Date(now);
  tmrMorning.setDate(now.getDate() + 1);
  tmrMorning.setHours(9, 0, 0, 0);

  const tmrAfternoon = new Date(now);
  tmrAfternoon.setDate(now.getDate() + 1);
  tmrAfternoon.setHours(14, 0, 0, 0);

  const nextMon = new Date(now);
  const daysUntilMon = (8 - now.getDay()) % 7 || 7;
  nextMon.setDate(now.getDate() + daysUntilMon);
  nextMon.setHours(9, 0, 0, 0);

  const weekNames = t("compose.weekdaysSunFirst").split(",");
  return [
    {
      id: "tmr-am",
      label: t("compose.presetTomorrowMorning"),
      value: formatLocalMinute(tmrMorning),
      weekday: weekNames[tmrMorning.getDay()],
    },
    {
      id: "tmr-pm",
      label: t("compose.presetTomorrowAfternoon"),
      value: formatLocalMinute(tmrAfternoon),
      weekday: weekNames[tmrAfternoon.getDay()],
    },
    {
      id: "mon-am",
      label: t("compose.presetNextMonMorning"),
      value: formatLocalMinute(nextMon),
      weekday: weekNames[nextMon.getDay()],
    },
  ];
}

export function ScheduleSendModal({ draftId }: { draftId: string }) {
  const { workspace, composeStore, toastStore } = useApp();
  const { t } = useI18n();
  const setSchedule = useDraftSchedule();
  const presets = useMemo(() => buildSchedulePresets(t), [t]);
  const [customTime, setCustomTime] = useState(
    composeStore.draft?.scheduledAt || presets[0].value,
  );

  const applyTime = (timeText: string) => {
    const parsedMs = new Date(timeText.replace(" ", "T")).getTime();
    if (!Number.isFinite(parsedMs) || parsedMs <= Date.now()) {
      toastStore.pushToast({
        tone: "warning",
        title: t("toasts.pickFutureTime"),
      });
      return;
    }
    setSchedule(draftId, {
      scheduledAt: timeText,
      scheduledAtUnixMs: parsedMs,
    });
    workspace.setOverlay({ type: "none" });
  };

  return (
    <ModalShell
      heading={t("compose.scheduleHeading")}
      subtitle={t("compose.scheduleSubtitle")}
      maxWidth={460}
      cardClassName="schedule-send-modal"
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <span className="text-xs text-muted">
            {t("compose.scheduleFooterHint")}
          </span>
          <div className="row">
            <Button
              variant="secondary"
              onClick={() => workspace.setOverlay({ type: "none" })}
            >
              {t("common.cancel")}
            </Button>
            <Button onClick={() => applyTime(customTime)}>
              {t("compose.confirmTimeBtn")}
            </Button>
          </div>
        </>
      }
    >
      <div className="schedule-presets">
        {presets.map((p) => (
          <Button
            variant="plain"
            key={p.id}
            className="schedule-preset"
            onClick={() => applyTime(p.value)}
          >
            <Icon name="clock" size={15} />
            <strong>{p.label}</strong>
            <time dateTime={p.value.replace(" ", "T")}>
              <span>{p.value.slice(0, 10)}</span>
              <span>{p.weekday}</span>
              <strong>{p.value.slice(11)}</strong>
            </time>
          </Button>
        ))}
      </div>

      <div className="settings-card">
        <Label style={{ fontSize: 13, fontWeight: 600 }}>
          {t("compose.customScheduleLabel")}
        </Label>
        <DateTimePicker
          value={customTime}
          onChange={setCustomTime}
          ariaLabel={t("compose.customScheduleAria")}
        />
      </div>
    </ModalShell>
  );
}
