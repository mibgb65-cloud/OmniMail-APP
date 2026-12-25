import { useEffect, type RefObject } from "react";

export interface PopoverGeometry {
  left: number;
  top?: number;
  bottom?: number;
  width: number;
  maxHeight?: number;
  side: "bottom" | "top";
}

export function computePopoverGeometry(
  triggerEl: HTMLElement,
  estHeight: number,
  minWidth = 176,
  heightLimit = 260,
): PopoverGeometry {
  const r = triggerEl.getBoundingClientRect();
  const modal = triggerEl.closest(".modal-card");
  const bounds = modal?.getBoundingClientRect();
  const footerTop =
    modal?.querySelector(".modal-footer")?.getBoundingClientRect().top ??
    Infinity;
  const bottomLimit = Math.min(window.innerHeight - 14, footerTop - 6);
  const spaceBelow = bottomLimit - r.bottom - 6;
  const spaceAbove = r.top - 16;
  const flipUp = spaceBelow < estHeight && spaceAbove > spaceBelow;
  const leftEdge = Math.max(10, bounds?.left ?? 0);
  const rightEdge = Math.min(window.innerWidth - 10, bounds?.right ?? Infinity);
  const maxWidth = Math.max(120, rightEdge - leftEdge);
  const width = Math.min(Math.max(r.width, minWidth), maxWidth);
  // 宽菜单会侵入弹窗正文的 20px 内边距时，优先与触发器右缘对齐。
  const rightLimit = bounds ? rightEdge - 20 : rightEdge;
  const preferredLeft = r.left + width > rightLimit ? r.right - width : r.left;
  const left = Math.max(leftEdge, Math.min(preferredLeft, rightEdge - width));
  const maxHeight = Math.max(
    120,
    Math.min(heightLimit, Math.floor(flipUp ? spaceAbove : spaceBelow)),
  );

  return flipUp
    ? {
        side: "top",
        left,
        width,
        maxHeight,
        bottom: window.innerHeight - r.top + 6,
      }
    : { side: "bottom", left, width, maxHeight, top: r.bottom + 6 };
}

export function positionActionMenu(
  x: number,
  y: number,
  minWidth: number,
  count: number,
) {
  const estHeight = count * 32 + 16;
  const flipUp = y + estHeight > window.innerHeight - 12 && y > estHeight + 16;
  const left = Math.max(10, Math.min(x, window.innerWidth - minWidth - 12));
  const top = flipUp
    ? Math.max(10, y - estHeight - 6)
    : Math.max(10, Math.min(y, window.innerHeight - estHeight - 12));
  return {
    flipUp,
    style: { left, top, minWidth, maxHeight: window.innerHeight - top - 12 },
  };
}

export function buildCalendarCells(year: number, month: number) {
  const startOffset = (new Date(year, month, 1).getDay() + 6) % 7;
  const daysInMonth = new Date(year, month + 1, 0).getDate();
  const prevMonthDays = new Date(year, month, 0).getDate();
  const cells: Array<{ y: number; m: number; d: number; muted: boolean }> = [];

  for (let i = startOffset - 1; i >= 0; i -= 1) {
    const pm = month === 0 ? 11 : month - 1;
    const py = month === 0 ? year - 1 : year;
    cells.push({ y: py, m: pm, d: prevMonthDays - i, muted: true });
  }
  for (let d = 1; d <= daysInMonth; d += 1) {
    cells.push({ y: year, m: month, d, muted: false });
  }
  while (cells.length % 7 !== 0) {
    const nd = cells.length - startOffset - daysInMonth + 1;
    const nm = month === 11 ? 0 : month + 1;
    const ny = month === 11 ? year + 1 : year;
    cells.push({ y: ny, m: nm, d: nd, muted: true });
  }
  return cells;
}

export function usePopoverDismiss(
  isOpen: boolean,
  triggerRef: RefObject<HTMLElement | null>,
  menuRef: RefObject<HTMLElement | null>,
  onClose: () => void,
  { ignoreOutsideScroll = false }: { ignoreOutsideScroll?: boolean } = {},
) {
  useEffect(() => {
    if (!isOpen) return;
    const onPointerDown = (e: MouseEvent) => {
      const t = e.target as Node | null;
      if (triggerRef.current?.contains(t) || menuRef.current?.contains(t)) {
        return;
      }
      onClose();
    };
    const onKeyCapture = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopImmediatePropagation();
        onClose();
        triggerRef.current?.focus({ preventScroll: true });
      }
    };
    const onScroll = (e: Event) => {
      if (e.target instanceof Node && menuRef.current?.contains(e.target))
        return;
      onClose();
    };
    window.addEventListener("mousedown", onPointerDown);
    window.addEventListener("resize", onClose);
    if (!ignoreOutsideScroll) window.addEventListener("scroll", onScroll, true);
    window.addEventListener("keydown", onKeyCapture, true);
    return () => {
      window.removeEventListener("mousedown", onPointerDown);
      window.removeEventListener("resize", onClose);
      window.removeEventListener("scroll", onScroll, true);
      window.removeEventListener("keydown", onKeyCapture, true);
    };
  }, [isOpen, triggerRef, menuRef, onClose, ignoreOutsideScroll]);
}
