import { useLayoutEffect, useRef, useState, type UIEvent } from "react";
import { mailReaderScrollFlags } from "../../../state/mailListArrivalPolicy";

const AT_TOP = { scrolled: false, showReturnTop: false };

export function useReaderScroll(scrollScope: string, hasThread: boolean) {
  const [scrollState, setScrollState] = useState<{
    scope: string;
    scrolled: boolean;
    showReturnTop: boolean;
  }>();
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const lastPosition = useRef("");

  const { scrolled, showReturnTop } =
    scrollScope && scrollState?.scope === scrollScope ? scrollState : AT_TOP;

  useLayoutEffect(() => {
    // 列表摘要先到，会话详情到达后再定位。收起写信返回时保留阅读进度。
    const position = scrollScope + ":" + hasThread;
    if (lastPosition.current === position) return;
    lastPosition.current = position;
    const viewport = scrollRef.current;
    if (!viewport) return;
    viewport.scrollTop = 0;
    if (!hasThread) return;
    const card = viewport.querySelector('.thread-card[aria-current="true"]');
    if (!card) return;
    const top =
      card.getBoundingClientRect().top - viewport.getBoundingClientRect().top;
    if (top > viewport.clientHeight / 2) viewport.scrollTop = top - 16;
  }, [scrollScope, hasThread]);

  const onScroll = (event: UIEvent<HTMLDivElement>) => {
    const el = event.currentTarget;
    const flags =
      el.scrollHeight > el.clientHeight
        ? mailReaderScrollFlags(el.scrollTop)
        : AT_TOP;
    setScrollState((prev) =>
      prev?.scope === scrollScope &&
      prev.scrolled === flags.scrolled &&
      prev.showReturnTop === flags.showReturnTop
        ? prev
        : { scope: scrollScope, ...flags },
    );
  };

  return { scrollRef, scrolled, showReturnTop, onScroll };
}
