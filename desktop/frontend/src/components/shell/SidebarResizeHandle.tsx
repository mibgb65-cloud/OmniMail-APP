import { useRef } from "react";
import { useI18n } from "../../i18n";
import type { SidebarResizeProps } from "./useSidebarLayout";

export function SidebarResizeHandle({
  width,
  min,
  max,
  onResize,
  onReset,
  onDragging,
}: SidebarResizeProps) {
  const { t } = useI18n();
  const drag = useRef<{ pointer: number; x: number; width: number } | null>(
    null,
  );

  return (
    <div
      className="sidebar-resize-handle"
      role="separator"
      tabIndex={0}
      aria-label={t("sidebar.resizeAria")}
      aria-controls="main-sidebar-pane"
      aria-orientation="vertical"
      aria-valuenow={width}
      aria-valuemin={min}
      aria-valuemax={max}
      aria-valuetext={t("sidebar.resizeValueText", { width })}
      title={t("sidebar.resizeTitle")}
      onDoubleClick={(e) => {
        e.preventDefault();
        onReset();
      }}
      onPointerDown={(e) => {
        if (!e.isPrimary || e.button !== 0) return;
        drag.current = { pointer: e.pointerId, x: e.clientX, width };
        e.currentTarget.setPointerCapture(e.pointerId);
        onDragging(true);
      }}
      onPointerMove={(e) => {
        const start = drag.current;
        if (start?.pointer === e.pointerId) {
          onResize(start.width + e.clientX - start.x);
        }
      }}
      onLostPointerCapture={(e) => {
        if (drag.current?.pointer !== e.pointerId) return;
        drag.current = null;
        onDragging(false);
      }}
      onKeyDown={(e) => {
        const step = e.shiftKey ? 32 : 8;
        const next = {
          ArrowRight: width + step,
          ArrowLeft: width - step,
          Home: min,
          End: max,
        }[e.key as "ArrowRight" | "ArrowLeft" | "Home" | "End"];
        if (typeof next !== "number") return;
        e.preventDefault();
        e.stopPropagation();
        onResize(next);
      }}
    />
  );
}
