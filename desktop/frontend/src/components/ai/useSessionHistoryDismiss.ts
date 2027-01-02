import { useEffect, type RefObject } from "react";

export function useSessionHistoryDismiss({
  open,
  trigger,
  panel,
  close,
  onEscape,
  onScroll,
}: {
  open: boolean;
  trigger: RefObject<HTMLButtonElement | null>;
  panel: RefObject<HTMLDivElement | null>;
  close: () => void;
  onEscape: () => void;
  onScroll: () => void;
}) {
  useEffect(() => {
    if (!open) return;
    const pointer = (event: PointerEvent) => {
      const target = event.target as HTMLElement | null;
      if (target?.closest(".agent-session-context-menu, .mcp-approval-dock"))
        return;
      if (
        !panel.current?.contains(target) &&
        !trigger.current?.contains(target)
      )
        close();
    };
    const key = (event: KeyboardEvent) => {
      if (event.key !== "Escape") return;
      event.preventDefault();
      event.stopImmediatePropagation();
      onEscape();
    };
    const scroll = (event: Event) => {
      const target = event.target as HTMLElement | null;
      if (
        target instanceof Element &&
        target.closest(".agent-session-context-menu, .mcp-approval-dock")
      )
        return;
      if (panel.current?.contains(target)) onScroll();
      else close();
    };
    window.addEventListener("pointerdown", pointer);
    window.addEventListener("keydown", key, true);
    window.addEventListener("resize", close);
    window.addEventListener("scroll", scroll, true);
    return () => {
      window.removeEventListener("pointerdown", pointer);
      window.removeEventListener("keydown", key, true);
      window.removeEventListener("resize", close);
      window.removeEventListener("scroll", scroll, true);
    };
  }, [open, trigger, panel, close, onEscape, onScroll]);
}
