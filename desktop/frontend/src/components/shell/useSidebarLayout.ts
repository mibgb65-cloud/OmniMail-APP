import { useCallback, useEffect, useState } from "react";
import type { ViewportMode } from "../../state/useViewportMode";

export const DEFAULT_SIDEBAR_WIDTH = 224;
export const LAPTOP_SIDEBAR_WIDTH = 196;
export const MIN_SIDEBAR_WIDTH = 180;
export const MAX_SIDEBAR_WIDTH = 320;
export const ICON_RAIL_WIDTH = 60;

const COLLAPSED_KEY = "omnimail.sidebar-collapsed";
const WIDTH_KEY = "omnimail.sidebar-width";

export function clampSidebarWidth(width: number): number {
  if (!Number.isFinite(width)) return DEFAULT_SIDEBAR_WIDTH;
  return Math.round(
    Math.min(MAX_SIDEBAR_WIDTH, Math.max(MIN_SIDEBAR_WIDTH, width)),
  );
}

function readStoredCollapsed(): boolean {
  try {
    return window.localStorage.getItem(COLLAPSED_KEY) === "1";
  } catch {
    return false;
  }
}

function readStoredWidth(): number | null {
  try {
    const raw = window.localStorage.getItem(WIDTH_KEY);
    if (raw === null) return null;
    const parsed = Number(raw);
    return Number.isFinite(parsed) ? clampSidebarWidth(parsed) : null;
  } catch {
    return null;
  }
}

function isEditableElement(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el) return false;
  const tag = el.tagName;
  return (
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    el.isContentEditable
  );
}

export interface SidebarResizeProps {
  width: number;
  min: number;
  max: number;
  onResize: (nextWidth: number) => void;
  onReset: () => void;
  onDragging: (dragging: boolean) => void;
}

export function useSidebarLayout(viewport: ViewportMode, enabled: boolean) {
  const [collapsed, setCollapsed] = useState(readStoredCollapsed);
  const [customWidth, setCustomWidth] = useState<number | null>(
    readStoredWidth,
  );
  const [isResizing, setIsResizing] = useState(false);

  const defaultWidth =
    viewport === "laptop" ? LAPTOP_SIDEBAR_WIDTH : DEFAULT_SIDEBAR_WIDTH;
  const width = customWidth ?? defaultWidth;
  const isCompact = viewport === "compact";
  const effectiveCollapsed = isCompact || collapsed;
  const effectiveWidth = effectiveCollapsed ? ICON_RAIL_WIDTH : width;

  const toggleCollapsed = useCallback(() => {
    setCollapsed((prev) => !prev);
  }, []);

  const resetWidth = useCallback(() => {
    setCustomWidth(null);
    try {
      window.localStorage.removeItem(WIDTH_KEY);
    } catch {
      // 忽略本地存储不可用场景
    }
  }, []);

  useEffect(() => {
    try {
      window.localStorage.setItem(COLLAPSED_KEY, collapsed ? "1" : "0");
    } catch {
      // 忽略本地存储不可用场景
    }
  }, [collapsed]);

  useEffect(() => {
    if (isResizing || customWidth === null) return;
    try {
      window.localStorage.setItem(WIDTH_KEY, String(customWidth));
    } catch {
      // 忽略本地存储不可用场景
    }
  }, [customWidth, isResizing]);

  useEffect(() => {
    if (!enabled || isCompact) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (
        !(e.ctrlKey || e.metaKey) ||
        e.altKey ||
        e.shiftKey ||
        e.key.toLowerCase() !== "b"
      ) {
        return;
      }
      if (isEditableElement(e.target)) return;
      e.preventDefault();
      setCollapsed((prev) => !prev);
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [enabled, isCompact]);

  const resize: SidebarResizeProps = {
    width,
    min: MIN_SIDEBAR_WIDTH,
    max: MAX_SIDEBAR_WIDTH,
    onResize: (next) => setCustomWidth(clampSidebarWidth(next)),
    onReset: resetWidth,
    onDragging: setIsResizing,
  };

  return {
    collapsed: effectiveCollapsed,
    manualCollapsed: collapsed,
    toggleCollapsed,
    width,
    effectiveWidth,
    isResizing,
    resize,
  };
}
