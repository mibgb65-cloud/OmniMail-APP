import {
  useLayoutEffect,
  useRef,
  useState,
  type PointerEvent,
  type KeyboardEvent,
} from "react";

const key = "omnimail.agent.companion.position";
type Position = { right: number; bottom: number };
function readPosition(): Position | undefined {
  try {
    const value = JSON.parse(localStorage.getItem(key) ?? "null");
    if (Number.isFinite(value?.right) && Number.isFinite(value?.bottom))
      return value;
  } catch {
    return undefined;
  }
}
function restrict(node: HTMLElement, p: Position) {
  return {
    right: Math.max(
      12,
      Math.min(p.right, window.innerWidth - node.offsetWidth - 12),
    ),
    bottom: Math.max(
      12,
      Math.min(p.bottom, window.innerHeight - node.offsetHeight - 56),
    ),
  };
}
export function useWindowPosition(hasNotices: boolean) {
  const ref = useRef<HTMLElement>(null);
  const drag = useRef<{
    id: number;
    x: number;
    y: number;
    start: Position;
  } | null>(null);
  const [position, setPosition] = useState(readPosition);
  const [clearance, setClearance] = useState(0);
  useLayoutEffect(() => {
    const node = ref.current;
    const stack = document.querySelector<HTMLElement>(".toast-stack");
    if (!node || !stack || !hasNotices) return;
    const adjust = () => {
      const area = stack.getBoundingClientRect();
      const box = node.getBoundingClientRect();
      const overlaps = box.left < area.right + 10 && box.right > area.left - 10;
      setClearance(
        overlaps ? Math.max(0, window.innerHeight - area.top + 12) : 0,
      );
    };
    const watch = new ResizeObserver(adjust);
    watch.observe(stack);
    watch.observe(node);
    window.addEventListener("resize", adjust);
    adjust();
    return () => {
      watch.disconnect();
      window.removeEventListener("resize", adjust);
    };
  }, [hasNotices, position?.right]);
  useLayoutEffect(() => {
    const node = ref.current;
    if (!node) return;
    const clamp = () => setPosition((p) => (p ? restrict(node, p) : p));
    const observer = new ResizeObserver(clamp);
    observer.observe(node);
    window.addEventListener("resize", clamp);
    clamp();
    return () => {
      observer.disconnect();
      window.removeEventListener("resize", clamp);
    };
  }, []);
  function current() {
    const rect = ref.current!.getBoundingClientRect();
    return {
      right: window.innerWidth - rect.right,
      bottom: window.innerHeight - rect.bottom,
    };
  }
  function place(next: Position, save = false) {
    const fixed = restrict(ref.current!, next);
    setPosition(fixed);
    if (save) {
      try {
        localStorage.setItem(key, JSON.stringify(fixed));
      } catch {
        /* 本次拖动仍然生效。 */
      }
    }
  }
  function move(e: PointerEvent<HTMLElement>) {
    const base = drag.current;
    if (!base || base.id !== e.pointerId) return;
    place(
      {
        right: base.start.right + base.x - e.clientX,
        bottom: base.start.bottom + base.y - e.clientY,
      },
      e.type === "pointerup",
    );
  }
  const handle = {
    onPointerDown: (e: PointerEvent<HTMLElement>) => {
      if (e.button !== 0 || !e.isPrimary) return;
      e.currentTarget.setPointerCapture(e.pointerId);
      drag.current = {
        id: e.pointerId,
        x: e.clientX,
        y: e.clientY,
        start: current(),
      };
    },
    onPointerMove: move,
    onPointerUp: (e: PointerEvent<HTMLElement>) => {
      move(e);
      drag.current = null;
    },
    onLostPointerCapture: () => {
      drag.current = null;
    },
    onKeyDown: (e: KeyboardEvent<HTMLElement>) => {
      const delta = (
        {
          ArrowUp: [0, 16],
          ArrowDown: [0, -16],
          ArrowLeft: [16, 0],
          ArrowRight: [-16, 0],
        } as Record<string, number[]>
      )[e.key];
      if (!delta) return;
      e.preventDefault();
      e.stopPropagation();
      const start = current();
      place(
        { right: start.right + delta[0], bottom: start.bottom + delta[1] },
        true,
      );
    },
  };
  const style =
    hasNotices && clearance
      ? {
          ...position,
          bottom: Math.max(clearance, position?.bottom ?? 24),
          maxHeight: "calc(100dvh - " + (clearance + 60) + "px)",
        }
      : position;
  return { ref, handle, position: style };
}
