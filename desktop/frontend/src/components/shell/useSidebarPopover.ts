import {
  useCallback,
  useEffect,
  useId,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent,
} from "react";
import {
  computePopoverGeometry,
  usePopoverDismiss,
  type PopoverGeometry,
} from "../common/popoverPosition";

type SidebarGeometry = Omit<PopoverGeometry, "side"> & {
  side: PopoverGeometry["side"] | "right";
};

type Placement = "vertical" | "right-end" | "right-start";

function sidebarGeometry(
  button: HTMLButtonElement,
  placement: Placement,
): SidebarGeometry {
  const anchor = button.getBoundingClientRect();
  const width = placement === "right-start" ? 220 : 248;
  const fitsRight = anchor.right + width + 16 <= window.innerWidth;
  if (placement === "right-start" && fitsRight) {
    const left = anchor.right + 6;
    const notice = document
      .querySelector(".toast-stack")
      ?.getBoundingClientRect();
    const overlaps =
      notice &&
      notice.height > 0 &&
      notice.left < left + width &&
      notice.right > left;
    const bottom =
      overlaps && notice.top > anchor.top + 12
        ? notice.top - 8
        : window.innerHeight - 12;
    const maxHeight = Math.min(404, bottom - 12);
    return {
      left,
      top: Math.max(12, Math.min(anchor.top, bottom - maxHeight)),
      width,
      maxHeight,
      side: "right",
    };
  }
  if (placement === "right-end" && fitsRight && anchor.bottom >= 180) {
    return {
      left: anchor.right + 6,
      bottom: window.innerHeight - anchor.bottom,
      width,
      maxHeight: Math.min(400, anchor.bottom - 12),
      side: "right",
    };
  }
  return computePopoverGeometry(button, 300, width, 400);
}

export function useSidebarPopover(enabled: boolean, placement: Placement) {
  const id = useId();
  const trigger = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const [geometry, setGeometry] = useState<SidebarGeometry | null>(null);
  const timer = useRef<number | undefined>(undefined);
  const pinned = useRef(false);
  if (!enabled && geometry) setGeometry(null);
  const stop = useCallback(() => {
    window.clearTimeout(timer.current);
    timer.current = undefined;
  }, []);
  const close = useCallback(() => {
    stop();
    pinned.current = false;
    setGeometry(null);
  }, [stop]);
  const show = () => {
    stop();
    if (enabled && trigger.current && !geometry)
      setGeometry(sidebarGeometry(trigger.current, placement));
  };
  usePopoverDismiss(enabled && !!geometry, trigger, menu, close);
  useLayoutEffect(() => {
    if (geometry) {
      menu.current
        ?.querySelector('[aria-checked="true"]')
        ?.scrollIntoView({ block: "nearest" });
    }
  }, [geometry]);
  useEffect(() => {
    window.addEventListener("blur", close);
    return () => {
      window.removeEventListener("blur", close);
      stop();
    };
  }, [close, stop]);
  useEffect(() => {
    if (!enabled) {
      stop();
      pinned.current = false;
    }
  }, [enabled, stop]);
  const enter = () => {
    stop();
    if (!geometry && enabled) timer.current = window.setTimeout(show, 125);
  };
  const leave = () => {
    stop();
    if (!pinned.current && !menu.current?.contains(document.activeElement))
      timer.current = window.setTimeout(close, 190);
  };
  const focusItem = (end = false, current = false) => {
    const selected = menu.current?.querySelector<HTMLButtonElement>(
      '[aria-checked="true"]',
    );
    if (current && selected) {
      selected.focus();
      return;
    }
    const choices = menu.current?.querySelectorAll<HTMLButtonElement>(
      "button:not(:disabled)",
    );
    if (choices?.length) choices[end ? choices.length - 1 : 0]?.focus();
  };
  const openPinned = (focus = false, end = false, current = false) => {
    pinned.current = true;
    show();
    if (focus) requestAnimationFrame(() => focusItem(end, current));
  };
  const onTriggerKeyDown = (e: KeyboardEvent<HTMLButtonElement>) => {
    if (
      e.key === "ArrowDown" ||
      e.key === "ArrowUp" ||
      (e.key === "ArrowRight" && placement === "right-start")
    ) {
      e.preventDefault();
      openPinned(true, e.key === "ArrowUp");
    } else if (e.key === "Tab" && geometry) close();
  };
  const onMenuKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (
      e.key === "Tab" ||
      (e.key === "ArrowLeft" && placement === "right-start")
    ) {
      if (e.key === "ArrowLeft") e.preventDefault();
      close();
      trigger.current?.focus({ preventScroll: true });
      return;
    }
    if (!["Home", "End", "ArrowDown", "ArrowUp"].includes(e.key)) return;
    e.preventDefault();
    const choices = Array.from(
      e.currentTarget.querySelectorAll<HTMLButtonElement>(
        "button:not(:disabled)",
      ),
    );
    if (!choices.length) return;
    const index = choices.indexOf(document.activeElement as HTMLButtonElement);
    if (e.key === "Home" || e.key === "End") focusItem(e.key === "End");
    else
      choices[
        (index + (e.key === "ArrowDown" ? 1 : -1) + choices.length) %
          choices.length
      ]?.focus();
  };
  return {
    id,
    trigger,
    menu,
    geometry: enabled ? geometry : null,
    close,
    enter,
    leave,
    stop,
    onTriggerKeyDown,
    onMenuKeyDown,
    activate: (byKeyboard: boolean) => {
      if (geometry && pinned.current) close();
      else openPinned(byKeyboard, false, byKeyboard);
    },
  };
}
