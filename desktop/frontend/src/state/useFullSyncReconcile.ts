import { useEffect, useLayoutEffect, useRef } from "react";
import { normalizeFullSyncStatus, type FullSyncState } from "../types/fullSync";

export type FullSyncMergeSource = "snapshot" | "event" | "action";

export interface FullSyncMergeOptions {
  source?: FullSyncMergeSource;
  force?: boolean;
}

export interface FullSyncListMergeOptions {
  source?: FullSyncMergeSource;
  forceAccountId?: string;
}

export const FULL_SYNC_RECONCILE_INTERVAL_MS = 4000;

function isTerminalOrPaused(state: FullSyncState["state"]): boolean {
  return state === "completed" || state === "paused" || state === "error";
}

export function mergeFullSyncEntry(
  prev: FullSyncState | undefined,
  rawIncoming: FullSyncState,
  options: FullSyncMergeOptions = {},
): FullSyncState {
  const incoming: FullSyncState = {
    ...rawIncoming,
    state: normalizeFullSyncStatus(rawIncoming.state),
  };
  if (!prev || options.force) return incoming;

  const prevAt = prev.updatedAt ?? 0;
  const nextAt = incoming.updatedAt ?? 0;

  if (prevAt > 0) {
    if (nextAt === 0 || nextAt < prevAt) {
      return prev;
    }
    if (nextAt === prevAt) {
      const source = options.source ?? "snapshot";
      if (source !== "action") {
        if (isTerminalOrPaused(prev.state) && incoming.state === "running") {
          return prev;
        }
        if (
          source === "snapshot" &&
          prev.state === "idle" &&
          incoming.state === "running"
        ) {
          return prev;
        }
        if (
          source === "snapshot" &&
          prev.state === "running" &&
          incoming.state === "running" &&
          (incoming.fetchedCount < prev.fetchedCount ||
            incoming.localSynced < prev.localSynced)
        ) {
          return prev;
        }
      }
    }
  }

  return incoming;
}

export function mergeFullSyncList(
  prev: ReadonlyMap<string, FullSyncState>,
  list: readonly FullSyncState[],
  options: FullSyncListMergeOptions = {},
): Map<string, FullSyncState> {
  const next = new Map<string, FullSyncState>();
  for (const item of list) {
    if (!item.accountId) continue;
    const force =
      options.forceAccountId === "*" ||
      options.forceAccountId === item.accountId;
    next.set(
      item.accountId,
      mergeFullSyncEntry(prev.get(item.accountId), item, {
        source: options.source,
        force,
      }),
    );
  }
  return next;
}

export function useFullSyncReconcile({
  hasRunning,
  onReconcile,
  intervalMs = FULL_SYNC_RECONCILE_INTERVAL_MS,
}: {
  hasRunning: boolean;
  onReconcile: () => Promise<void>;
  intervalMs?: number;
}) {
  const reconcileRef = useRef(onReconcile);
  const inFlightRef = useRef(false);

  useLayoutEffect(() => {
    reconcileRef.current = onReconcile;
  });

  useEffect(() => {
    if (!hasRunning) return;
    let disposed = false;
    const timer = window.setInterval(() => {
      if (disposed || inFlightRef.current) return;
      inFlightRef.current = true;
      void reconcileRef.current().finally(() => {
        inFlightRef.current = false;
      });
    }, intervalMs);
    return () => {
      disposed = true;
      window.clearInterval(timer);
    };
  }, [hasRunning, intervalMs]);
}
