import { useEffect, useLayoutEffect, useState, type RefObject } from "react";

export function useSyncPopoverOverlay(
  open: boolean,
  anchorRef: RefObject<HTMLElement | null>,
  popRef: RefObject<HTMLDivElement | null>,
  onClose: () => void,
) {
  const [coords, setCoords] = useState({ top: 64, left: 16, width: 486 });

  useLayoutEffect(() => {
    if (!open) return;
    const updatePosition = () => {
      const el = anchorRef.current;
      if (!el) return;
      const r = el.getBoundingClientRect();
      const width = Math.min(486, Math.max(320, window.innerWidth - 24));
      const left = Math.max(
        12,
        Math.min(r.left, window.innerWidth - width - 12),
      );
      setCoords({
        top: Math.round(r.bottom + 8),
        left: Math.round(left),
        width,
      });
    };
    updatePosition();
    window.addEventListener("resize", updatePosition);
    return () => window.removeEventListener("resize", updatePosition);
  }, [open, anchorRef]);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      const tNode = e.target as Node | null;
      if (
        !anchorRef.current?.contains(tNode) &&
        !popRef.current?.contains(tNode)
      ) {
        onClose();
      }
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      e.preventDefault();
      e.stopImmediatePropagation();
      onClose();
      anchorRef.current?.focus({ preventScroll: true });
    };
    window.addEventListener("mousedown", onDown);
    window.addEventListener("keydown", onKey, true);
    return () => {
      window.removeEventListener("mousedown", onDown);
      window.removeEventListener("keydown", onKey, true);
    };
  }, [open, anchorRef, popRef, onClose]);

  return coords;
}
