import { useEffect, useRef } from "react";
import { useI18n } from "../../i18n";
import { useMailListResize } from "../shell/useMailListLayout";

export function MailListResizeHandle() {
  const resize = useMailListResize();
  const { t } = useI18n();
  const drag = useRef<{ pointer: number; x: number; width: number } | null>(
    null,
  );

  const onDragging = resize?.onDragging;
  useEffect(() => {
    return () => {
      if (drag.current) {
        drag.current = null;
        onDragging?.(false);
      }
    };
  }, [onDragging]);

  if (!resize) return null;
  const { width, min, max, onResize, onReset } = resize;

  const stopDrag = (pointerId: number) => {
    if (drag.current?.pointer !== pointerId) return;
    drag.current = null;
    resize.onDragging(false);
  };

  return (
    <div
      className="mail-list-resize-handle"
      role="separator"
      tabIndex={0}
      aria-label={t("mailList.resizeAria")}
      aria-orientation="vertical"
      aria-valuenow={width}
      aria-valuemin={min}
      aria-valuemax={max}
      aria-valuetext={t("mailList.resizeValueText", { width })}
      title={t("mailList.resizeTitle")}
      onDoubleClick={(e) => {
        e.preventDefault();
        onReset();
      }}
      onPointerDown={(e) => {
        if (!e.isPrimary || e.button !== 0 || drag.current) return;
        drag.current = { pointer: e.pointerId, x: e.clientX, width };
        e.currentTarget.setPointerCapture?.(e.pointerId);
        resize.onDragging(true);
      }}
      onPointerMove={(e) => {
        const start = drag.current;
        if (start?.pointer === e.pointerId) {
          onResize(start.width + e.clientX - start.x);
        }
      }}
      onPointerUp={(e) => stopDrag(e.pointerId)}
      onPointerCancel={(e) => stopDrag(e.pointerId)}
      onLostPointerCapture={(e) => stopDrag(e.pointerId)}
      onKeyDown={(e) => {
        const step = e.shiftKey ? 32 : 8;
        const widths: Record<string, number> = {
          ArrowRight: width + step,
          ArrowLeft: width - step,
          Home: min,
          End: max,
        };
        const next = widths[e.key];
        if (typeof next !== "number") return;
        e.preventDefault();
        e.stopPropagation();
        onResize(next);
      }}
    />
  );
}
