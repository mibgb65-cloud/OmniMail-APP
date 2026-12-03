import { useCallback, useEffect, useMemo, useRef } from "react";
import {
  mergeHistoryFolders,
  snapshotHistoryFolders,
  type HistoryFoldersByAccount,
  type MailDeltaMeta,
  type RawMailDeltaInput,
} from "./historyMailDelta.ts";

export type MailDeltaPushInput =
  readonly string[] | RawMailDeltaInput | undefined;

export interface MailDeltaCoalescer {
  push: (input?: MailDeltaPushInput) => void;
  flushNow: () => void;
  reset: () => void;
  dispose: () => void;
}

function isStringArray(input: MailDeltaPushInput): input is readonly string[] {
  return Array.isArray(input);
}

/**
 * 将短时间高频到达的 omnimail:mail:delta 事件合并为每窗口一次列表与账户刷新，
 * 同时按账号聚合 historyFolders 与实时 addedIds，避免 14+ 账户并发同步时触发 IPC 风暴。
 */
export function createMailDeltaCoalescer(
  onFlush: (
    addedIds: string[],
    historyByAccount: HistoryFoldersByAccount,
    meta: MailDeltaMeta,
  ) => void,
  windowMs = 250,
  schedule: typeof setTimeout = setTimeout,
  cancel: typeof clearTimeout = clearTimeout,
): MailDeltaCoalescer {
  const pendingIds = new Set<string>();
  const pendingHistory = new Map<string, Set<string>>();
  let pendingNormalDelta = false;
  let timer: ReturnType<typeof setTimeout> | null = null;

  const clearPending = () => {
    if (timer !== null) {
      cancel(timer);
      timer = null;
    }
    pendingIds.clear();
    pendingHistory.clear();
    pendingNormalDelta = false;
  };

  const runFlush = () => {
    timer = null;
    const merged = [...pendingIds];
    const history = snapshotHistoryFolders(pendingHistory);
    const hasNormalDelta = pendingNormalDelta;
    pendingIds.clear();
    pendingHistory.clear();
    pendingNormalDelta = false;
    onFlush(merged, history, { hasNormalDelta });
  };

  return {
    push(input?: MailDeltaPushInput) {
      if (input === undefined) {
        pendingNormalDelta = true;
      } else if (isStringArray(input)) {
        pendingNormalDelta = true;
        for (const id of input) {
          if (id) pendingIds.add(id);
        }
      } else if (typeof input === "object") {
        let addedCount = 0;
        if (input.addedIds) {
          for (const id of input.addedIds) {
            if (id) {
              pendingIds.add(id);
              addedCount++;
            }
          }
        }
        const beforeHistoryCount = pendingHistory.size;
        mergeHistoryFolders(
          pendingHistory,
          input.accountId,
          input.historyFolders,
        );
        const hasHistory =
          Boolean(input.historyFolders && input.historyFolders.length > 0) ||
          pendingHistory.size > beforeHistoryCount;
        if (
          input.hasNormalDelta === true ||
          addedCount > 0 ||
          (input.hasNormalDelta !== false && !hasHistory)
        ) {
          pendingNormalDelta = true;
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
    reset: clearPending,
    dispose: clearPending,
  };
}

export function useMailDeltaCoalescer(
  onFlush: (
    addedIds: string[],
    historyByAccount: HistoryFoldersByAccount,
    meta: MailDeltaMeta,
  ) => void,
  windowMs = 250,
): {
  push: (input?: MailDeltaPushInput) => void;
  reset: () => void;
} {
  const flushRef = useRef(onFlush);
  const coalescerRef = useRef<MailDeltaCoalescer | null>(null);

  useEffect(() => {
    flushRef.current = onFlush;
  }, [onFlush]);

  useEffect(() => {
    const inst = createMailDeltaCoalescer(
      (ids, history, meta) => flushRef.current(ids, history, meta),
      windowMs,
    );
    coalescerRef.current = inst;
    return () => {
      inst.dispose();
      coalescerRef.current = null;
    };
  }, [windowMs]);

  const push = useCallback((input?: MailDeltaPushInput) => {
    coalescerRef.current?.push(input);
  }, []);

  const reset = useCallback(() => {
    coalescerRef.current?.reset();
  }, []);

  return useMemo(() => ({ push, reset }), [push, reset]);
}
