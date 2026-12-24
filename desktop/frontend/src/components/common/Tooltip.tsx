import { Kbd } from "../ui/kbd";
import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type FocusEvent,
  type ReactNode,
} from "react";
import { createPortal } from "react-dom";
import { formatPlatformShortcut, isMacClient } from "../../utils/platform";

export type TooltipPlacement = "bottom" | "top" | "right" | "left";

interface TooltipProps {
  label?: string;
  badge?: number | string;
  shortcut?: string;
  placement?: TooltipPlacement;
  delayMs?: number;
  children: ReactNode;
}

interface AnchorPos {
  left: number;
  top: number;
  side: TooltipPlacement;
}

let activeTooltipCount = 0;
let lastTooltipClosedAt = 0;

function getTargetElement(wrapper: HTMLElement): HTMLElement {
  return (wrapper.firstElementChild as HTMLElement | null) ?? wrapper;
}

export function Tooltip({
  label,
  badge,
  shortcut,
  placement = "bottom",
  delayMs = 350,
  children,
}: TooltipProps) {
  const [pos, setPos] = useState<AnchorPos | null>(null);
  const timerRef = useRef<number | null>(null);
  const triggerElRef = useRef<HTMLElement | null>(null);

  const clearTimer = useCallback(() => {
    if (timerRef.current !== null) {
      window.clearTimeout(timerRef.current);
      timerRef.current = null;
    }
  }, []);

  const hide = useCallback(() => {
    clearTimer();
    setPos(null);
  }, [clearTimer]);

  const computePos = useCallback(
    (el: HTMLElement, width = 120, height = 30): AnchorPos => {
      const r = el.getBoundingClientRect();
      const clamp = (value: number, max: number) =>
        Math.max(8, Math.min(value, max - 8));
      const maxX = window.innerWidth - width;
      const maxY = window.innerHeight - height;
      if (placement === "right" || placement === "left") {
        const right = window.innerWidth - r.right;
        const left = r.left;
        const useRight =
          placement === "right"
            ? right >= width + 16 || right >= left
            : left < width + 16 && right > left;
        return {
          left: clamp(useRight ? r.right + 8 : r.left - width - 8, maxX),
          // 左右侧的动画使用 translateY(-50%)，定位点取气泡中心。
          top: clamp(r.top + (r.height - height) / 2, maxY) + height / 2,
          side: useRight ? "right" : "left",
        };
      }
      const below = window.innerHeight - r.bottom;
      const above =
        placement === "top"
          ? r.top >= height + 14 || r.top >= below
          : below < height + 14 && r.top > below;
      return {
        left: clamp(r.left + (r.width - width) / 2, maxX),
        top: clamp(above ? r.top - height - 6 : r.bottom + 6, maxY),
        side: above ? "top" : "bottom",
      };
    },
    [placement],
  );

  const scheduleShow = useCallback(
    (wrapperEl: HTMLElement) => {
      if (!label) return;
      const target = getTargetElement(wrapperEl);
      triggerElRef.current = target;
      clearTimer();
      const isWarm =
        activeTooltipCount > 0 || Date.now() - lastTooltipClosedAt < 280;
      if (isWarm) {
        setPos(computePos(target));
        return;
      }
      timerRef.current = window.setTimeout(() => {
        if (target.isConnected) setPos(computePos(target));
      }, delayMs);
    },
    [label, clearTimer, computePos, delayMs],
  );

  useEffect(() => {
    if (!pos) return;
    activeTooltipCount += 1;
    window.addEventListener("scroll", hide, true);
    window.addEventListener("resize", hide);
    return () => {
      activeTooltipCount = Math.max(0, activeTooltipCount - 1);
      lastTooltipClosedAt = Date.now();
      window.removeEventListener("scroll", hide, true);
      window.removeEventListener("resize", hide);
      clearTimer();
    };
  }, [pos, hide, clearTimer]);

  const measureRef = useCallback(
    (node: HTMLDivElement | null) => {
      if (!node || !triggerElRef.current) return;
      const next = computePos(
        triggerElRef.current,
        node.offsetWidth,
        node.offsetHeight,
      );
      setPos((prev) =>
        prev &&
        (prev.left !== next.left ||
          prev.top !== next.top ||
          prev.side !== next.side)
          ? next
          : prev,
      );
    },
    [computePos],
  );

  if (!label) return <>{children}</>;

  return (
    <>
      <span
        style={{ display: "contents" }}
        onPointerEnter={(e) => {
          if (e.pointerType === "mouse") scheduleShow(e.currentTarget);
        }}
        onPointerLeave={hide}
        onPointerCancel={hide}
        onFocus={(e: FocusEvent<HTMLElement>) => {
          const target = e.target as HTMLElement | null;
          if (target?.matches?.(":focus-visible")) {
            scheduleShow(e.currentTarget);
          }
        }}
        onBlur={hide}
        onPointerDown={hide}
      >
        {children}
      </span>
      {pos &&
        createPortal(
          <div
            ref={measureRef}
            role="tooltip"
            data-side={pos.side}
            className="custom-tooltip"
            style={{ left: pos.left, top: pos.top }}
          >
            <span>{label}</span>
            {badge !== undefined && Number(badge) > 0 && (
              <span className="tooltip-badge">{badge}</span>
            )}
            {shortcut && (
              <Kbd className="tooltip-kbd">
                {formatPlatformShortcut(shortcut, isMacClient())}
              </Kbd>
            )}
          </div>,
          document.body,
        )}
    </>
  );
}
