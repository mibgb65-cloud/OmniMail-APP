import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
} from "react";

export const DEFAULT_MAIL_LIST_WIDTH = 328;
export const MIN_MAIL_LIST_WIDTH = 220;
export const MAX_MAIL_LIST_WIDTH = 480;
const WIDTH_KEY = "omnimail.mail-list-width";

export interface MailListResizeProps {
  width: number;
  min: number;
  max: number;
  onResize: (nextWidth: number) => void;
  onReset: () => void;
  onDragging: (dragging: boolean) => void;
}

export const MailListResizeContext = createContext<MailListResizeProps | null>(
  null,
);

export function useMailListResize() {
  return useContext(MailListResizeContext);
}

export function clampMailListWidth(
  width: number,
  maxWidth = MAX_MAIL_LIST_WIDTH,
): number {
  const limit = Number.isNaN(maxWidth)
    ? MAX_MAIL_LIST_WIDTH
    : Math.floor(maxWidth);
  const preferred = Number.isFinite(width)
    ? Math.round(width)
    : DEFAULT_MAIL_LIST_WIDTH;
  return Math.max(
    MIN_MAIL_LIST_WIDTH,
    Math.min(preferred, limit, MAX_MAIL_LIST_WIDTH),
  );
}

function readStoredWidth(): number | null {
  try {
    const raw = window.localStorage.getItem(WIDTH_KEY);
    if (!raw?.trim()) return null;
    const parsed = Number(raw);
    return Number.isFinite(parsed) ? clampMailListWidth(parsed) : null;
  } catch {
    return null;
  }
}

export function useMailListLayout(
  defaultWidth: number,
  availableWidth: number,
) {
  const [customWidth, setCustomWidth] = useState<number | null>(
    readStoredWidth,
  );
  const maxWidth = clampMailListWidth(MAX_MAIL_LIST_WIDTH, availableWidth);
  const [isResizing, setIsResizing] = useState(false);

  useEffect(() => {
    if (isResizing || customWidth === null) return;
    try {
      window.localStorage.setItem(WIDTH_KEY, String(customWidth));
    } catch {
      // 存储不可用时保留本次会话内宽度
    }
  }, [customWidth, isResizing]);

  const resetWidth = useCallback(() => {
    setCustomWidth(null);
    try {
      window.localStorage.removeItem(WIDTH_KEY);
    } catch {
      // 忽略本地存储不可用场景
    }
  }, []);

  const effectiveWidth = clampMailListWidth(
    customWidth ?? defaultWidth,
    maxWidth,
  );

  const resize: MailListResizeProps = {
    width: effectiveWidth,
    min: MIN_MAIL_LIST_WIDTH,
    max: maxWidth,
    onResize: (next) => setCustomWidth(clampMailListWidth(next, maxWidth)),
    onReset: resetWidth,
    onDragging: setIsResizing,
  };

  return { effectiveWidth, isResizing, resize };
}
