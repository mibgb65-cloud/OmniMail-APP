import { useCallback, useEffect, useRef } from "react";

export interface MailDeltaCoalescer {
  push: (addedIds?: readonly string[]) => void;
  flushNow: () => void;
  dispose: () => void;
}

/**
 * 将短时间高频到达的 omnimail:mail:delta 事件合并为每窗口一次列表与账户刷新，
 * 避免 14+ 账户并发同步时每秒触发数十次 IPC 查询与 React 全树重渲染。
 */
export function createMailDeltaCoalescer(
  onFlush: (addedIds: string[]) => void,
  windowMs = 250,
  schedule: typeof setTimeout = setTimeout,
  cancel: typeof clearTimeout = clearTimeout,
): MailDeltaCoalescer {
  const pendingIds = new Set<string>();
  let timer: ReturnType<typeof setTimeout> | null = null;

  const runFlush = () => {
    timer = null;
    const merged = [...pendingIds];
    pendingIds.clear();
    onFlush(merged);
  };

  return {
    push(addedIds?: readonly string[]) {
      if (addedIds) {
        for (const id of addedIds) {
          if (id) pendingIds.add(id);
        }
      }
      if (timer === null) {
        timer = schedule(runFlush, windowMs);
      }
    },
    flushNow() {
      if (timer !== null) {
        cancel(timer);
        runFlush();
      }
    },
    dispose() {
      if (timer !== null) {
        cancel(timer);
        timer = null;
      }
      pendingIds.clear();
    },
  };
}

export function useMailDeltaCoalescer(
  onFlush: (addedIds: string[]) => void,
  windowMs = 250,
): (addedIds?: readonly string[]) => void {
  const flushRef = useRef(onFlush);
  const coalescerRef = useRef<MailDeltaCoalescer | null>(null);

  useEffect(() => {
    flushRef.current = onFlush;
  }, [onFlush]);

  useEffect(() => {
    const inst = createMailDeltaCoalescer(
      (ids) => flushRef.current(ids),
      windowMs,
    );
    coalescerRef.current = inst;
    return () => {
      inst.dispose();
      coalescerRef.current = null;
    };
  }, [windowMs]);

  return useCallback((addedIds?: readonly string[]) => {
    coalescerRef.current?.push(addedIds);
  }, []);
}
