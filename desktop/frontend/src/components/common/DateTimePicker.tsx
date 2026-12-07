import {
  useCallback,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
} from "react";
import { createPortal } from "react-dom";
import { formatMonthName, useI18n } from "../../i18n";
import { useValuePresence } from "../../state/usePresence";
import { DateTimeSlotBar, pad2, parseDateTime } from "./DateTimeSlotBar";
import { Icon } from "./Icon";
import {
  buildCalendarCells,
  computePopoverGeometry,
  usePopoverDismiss,
  type PopoverGeometry,
} from "./popoverPosition";

interface DateTimePickerProps {
  value: string;
  onChange: (next: string) => void;
  mode?: "datetime" | "date";
  style?: CSSProperties;
  ariaLabel?: string;
}

export function DateTimePicker({
  value,
  onChange,
  mode = "datetime",
  style,
  ariaLabel,
}: DateTimePickerProps) {
  const { lang, t } = useI18n();
  const weekdays = t("common.weekdays").split(",");
  const parsed = parseDateTime(value);
  const now = new Date();
  const [viewYm, setViewYm] = useState({
    year: parsed.year,
    month: parsed.month,
  });
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const { rendered: activeGeo, closing } = useValuePresence(geo, 100);
  const btnRef = useRef<HTMLButtonElement | null>(null);
  const popRef = useRef<HTMLDivElement | null>(null);

  const isOpen = geo !== null;
  const close = useCallback(() => setGeo(null), []);
  usePopoverDismiss(isOpen, btnRef, popRef, close);

  const open = () => {
    const el = btnRef.current;
    if (!el) return;
    setViewYm({ year: parsed.year, month: parsed.month });
    setGeo(computePopoverGeometry(el, mode === "date" ? 268 : 352, 276));
  };

  const days = useMemo(
    () => buildCalendarCells(viewYm.year, viewYm.month),
    [viewYm],
  );

  const shiftMonth = (delta: -1 | 1) => {
    setViewYm((prev) => {
      const nextDate = new Date(prev.year, prev.month + delta, 1);
      return { year: nextDate.getFullYear(), month: nextDate.getMonth() };
    });
  };

  const commit = (y: number, m: number, d: number, tm: string) => {
    const datePart = `${y}-${pad2(m + 1)}-${pad2(d)}`;
    onChange(mode === "date" ? datePart : `${datePart} ${tm}`);
  };

  const displayText =
    mode === "date"
      ? `${parsed.year}-${pad2(parsed.month + 1)}-${pad2(parsed.day)}`
      : `${parsed.year}-${pad2(parsed.month + 1)}-${pad2(parsed.day)} ${parsed.time}`;

  return (
    <>
      <button
        ref={btnRef}
        type="button"
        data-open={isOpen ? "true" : "false"}
        className="dt-picker-trigger"
        style={style}
        aria-label={ariaLabel}
        onClick={() => (isOpen ? close() : open())}
      >
        <span className="row" style={{ gap: 7, minWidth: 0 }}>
          <Icon name="calendar" size={14} />
          <span className="truncate">{displayText}</span>
        </span>
        <Icon name="chevronDown" size={13} className="select-chevron" />
      </button>

      {activeGeo &&
        createPortal(
          <div
            ref={popRef}
            role="dialog"
            aria-label={t("common.pickDateTime")}
            data-side={activeGeo.side}
            data-closing={closing ? "true" : "false"}
            className="dt-picker-popover"
            style={{
              left: activeGeo.left,
              top: activeGeo.top,
              bottom: activeGeo.bottom,
            }}
          >
            <div className="row-between">
              <strong style={{ fontSize: 12.5 }}>
                {t("common.monthYear", {
                  year: viewYm.year,
                  month: formatMonthName(viewYm.month, lang),
                })}
              </strong>
              <div className="row" style={{ gap: 4 }}>
                <button
                  type="button"
                  className="icon-btn icon-btn-bordered"
                  style={{ width: 24, height: 24 }}
                  onClick={() => shiftMonth(-1)}
                  aria-label={t("common.prevMonth")}
                >
                  <Icon name="chevronLeft" size={12} />
                </button>
                <button
                  type="button"
                  className="icon-btn icon-btn-bordered"
                  style={{ width: 24, height: 24 }}
                  onClick={() => shiftMonth(1)}
                  aria-label={t("common.nextMonth")}
                >
                  <Icon name="chevronRight" size={12} />
                </button>
              </div>
            </div>

            <div className="dt-weekdays">
              {weekdays.map((w) => (
                <span key={w}>{w}</span>
              ))}
            </div>

            <div className="dt-days-grid">
              {days.map((c) => {
                const isSel =
                  c.y === parsed.year &&
                  c.m === parsed.month &&
                  c.d === parsed.day;
                const isToday =
                  c.y === now.getFullYear() &&
                  c.m === now.getMonth() &&
                  c.d === now.getDate();
                return (
                  <button
                    key={`${c.y}-${c.m}-${c.d}`}
                    type="button"
                    className={`dt-day-btn${c.muted ? " muted" : ""}${isToday && !isSel ? " today" : ""}${isSel ? " selected" : ""}`}
                    onClick={() => {
                      commit(c.y, c.m, c.d, parsed.time);
                      if (mode === "date") close();
                    }}
                  >
                    {pad2(c.d)}
                  </button>
                );
              })}
            </div>

            {mode === "datetime" && (
              <DateTimeSlotBar
                time={parsed.time}
                onPickTime={(slot, closeAfter) => {
                  commit(parsed.year, parsed.month, parsed.day, slot);
                  if (closeAfter) close();
                }}
              />
            )}
          </div>,
          document.body,
        )}
    </>
  );
}
