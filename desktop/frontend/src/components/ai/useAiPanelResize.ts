import { useEffect, useState } from "react";
import {
  aiWidthRange,
  clampAiWidth,
  DEFAULT_AI_WIDTH,
  MAX_AI_WIDTH,
  MIN_AI_WIDTH,
} from "./aiPanelWidth";

const widthKey = "omnimail.ai-panel-width";

function readWidth() {
  try {
    const saved = window.localStorage.getItem(widthKey);
    return saved === null
      ? DEFAULT_AI_WIDTH
      : clampAiWidth(Number(saved), MIN_AI_WIDTH, MAX_AI_WIDTH);
  } catch {
    return DEFAULT_AI_WIDTH;
  }
}

export function useAiPanelResize(availableWidth: number) {
  const [preferred, setPreferred] = useState(readWidth);
  const range = aiWidthRange(availableWidth);
  const [isResizing, setIsResizing] = useState(false);

  useEffect(() => {
    if (isResizing) return;
    try {
      window.localStorage.setItem(widthKey, String(preferred));
    } catch {
      // 存储不可用时仍保留本次会话内的宽度。
    }
  }, [preferred, isResizing]);

  const width = clampAiWidth(preferred, range.min, range.max);
  return {
    width,
    isResizing,
    separator: {
      ...range,
      width,
      onResize: (next: number) =>
        setPreferred(clampAiWidth(next, range.min, range.max)),
      onDragging: setIsResizing,
    },
  };
}
