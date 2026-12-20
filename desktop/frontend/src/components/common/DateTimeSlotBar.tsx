import { Button } from "../ui/button";
import { useEffect, useRef } from "react";
import { useI18n } from "../../i18n";

const QUICK_CHIPS = ["09:00", "10:30", "14:00", "15:30", "18:00"];

export function parseDateTime(raw: string) {
  const now = new Date();
  const m = raw
    .trim()
    .match(/^(\d{4})-(\d{2})-(\d{2})(?:[T\s]+(\d{2}:\d{2}))?/);
  return {
    year: m ? Number(m[1]) : now.getFullYear(),
    month: m ? Number(m[2]) - 1 : now.getMonth(),
    day: m ? Number(m[3]) : now.getDate(),
    time: m?.[4] ?? "09:00",
  };
}

export function pad2(n: number) {
  return String(n).padStart(2, "0");
}

const HALF_HOUR_SLOTS = Array.from({ length: 48 }, (_, idx) => {
  const hh = String(Math.floor(idx / 2)).padStart(2, "0");
  const mm = idx % 2 === 0 ? "00" : "30";
  return `${hh}:${mm}`;
});

export function DateTimeSlotBar({
  time,
  onPickTime,
}: {
  time: string;
  onPickTime: (slot: string, closeAfter: boolean) => void;
}) {
  const { t } = useI18n();
  const activeRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    activeRef.current?.scrollIntoView?.({ block: "nearest" });
  }, []);

  return (
    <div className="dt-time-section">
      <div className="row-between">
        <span className="text-xs text-muted">{t("common.timeLabel")}</span>
        <div className="dt-quick-chips">
          {QUICK_CHIPS.map((chip) => (
            <Button
              variant="plain"
              key={chip}
              className={`dt-time-chip${time === chip ? " active" : ""}`}
              onClick={() => onPickTime(chip, true)}
            >
              {chip}
            </Button>
          ))}
        </div>
      </div>

      <div
        className="dt-slot-grid"
        role="listbox"
        aria-label={t("common.timeLabel")}
      >
        {HALF_HOUR_SLOTS.map((slot) => {
          const isSelected = time === slot;
          return (
            <Button
              variant="plain"
              key={slot}
              ref={isSelected ? activeRef : undefined}
              role="option"
              aria-selected={isSelected}
              className={`dt-slot-btn${isSelected ? " active" : ""}`}
              onClick={() => onPickTime(slot, true)}
            >
              {slot}
            </Button>
          );
        })}
      </div>
    </div>
  );
}
