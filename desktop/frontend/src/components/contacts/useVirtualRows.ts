import { useCallback, useEffect, useRef, useState } from "react";

export const CONTACT_ROW_HEIGHT = 58;
export const CONTACT_ROW_GAP = 6;
const OVERSCAN = 6;
const DEFAULT_VIEWPORT = 600;

export function useVirtualRows(
  count: number,
  rowHeight = CONTACT_ROW_HEIGHT,
  gap = CONTACT_ROW_GAP,
  overscan = OVERSCAN,
) {
  const viewportRef = useRef<HTMLDivElement | null>(null);
  const [scrollTop, setScrollTop] = useState(0);
  const [viewportHeight, setViewportHeight] = useState(DEFAULT_VIEWPORT);

  useEffect(() => {
    const el = viewportRef.current;
    if (!el) return;
    const measure = () =>
      setViewportHeight(el.clientHeight || DEFAULT_VIEWPORT);
    measure();
    const observer =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver(measure);
    observer?.observe(el);
    return () => observer?.disconnect();
  }, []);

  const onScroll = useCallback((event: React.UIEvent<HTMLDivElement>) => {
    setScrollTop(event.currentTarget.scrollTop);
  }, []);

  const step = rowHeight + gap;
  const total = Math.max(0, count);
  const maxStart = Math.max(0, total - 1);
  const start = Math.min(
    Math.max(0, Math.floor(scrollTop / step) - overscan),
    maxStart,
  );
  const visibleCount = Math.ceil(viewportHeight / step) + overscan * 2;
  const end = Math.min(total, start + visibleCount);
  return {
    viewportRef,
    onScroll,
    start,
    end,
    topHeight: start > 0 ? start * step - gap : 0,
    bottomHeight: end < total ? (total - end) * step - gap : 0,
  };
}
