export interface LiveSyncProgress {
  accountId: string;
  status: "syncing" | "done" | "failed" | "partial";
  stage: string;
  current: number;
  total: number;
  mailbox?: string;
  startedAt?: number;
}

export function isLiveSyncProgress(data: unknown): data is LiveSyncProgress {
  if (!data || typeof data !== "object") return false;
  const { accountId, status, stage, current, total, mailbox, startedAt } =
    data as Partial<LiveSyncProgress>;
  return (
    typeof accountId === "string" &&
    accountId.length > 0 &&
    accountId.length <= 128 &&
    (status === "syncing" ||
      status === "done" ||
      status === "failed" ||
      status === "partial") &&
    typeof stage === "string" &&
    stage.length <= 128 &&
    typeof current === "number" &&
    Number.isSafeInteger(current) &&
    current >= 0 &&
    typeof total === "number" &&
    Number.isSafeInteger(total) &&
    total >= current &&
    (mailbox === undefined ||
      (typeof mailbox === "string" && mailbox.length <= 128)) &&
    (startedAt === undefined ||
      (typeof startedAt === "number" &&
        Number.isFinite(startedAt) &&
        startedAt >= 0))
  );
}

export function seedAccountSyncingProgress(
  prev: ReadonlyMap<string, LiveSyncProgress>,
  accountId: string,
  stage: string,
  nowMs = Date.now(),
): Map<string, LiveSyncProgress> {
  const existing = prev.get(accountId);
  if (existing?.status === "syncing") return new Map(prev);
  return new Map(prev).set(accountId, {
    accountId,
    status: "syncing",
    stage,
    current: 0,
    total: 0,
    startedAt: nowMs,
  });
}

export function upsertLiveSyncProgress(
  prev: ReadonlyMap<string, LiveSyncProgress>,
  p: LiveSyncProgress,
  nowMs = Date.now(),
): Map<string, LiveSyncProgress> {
  const prevEntry = prev.get(p.accountId);
  const startedAt =
    p.startedAt && p.startedAt > 0
      ? p.startedAt
      : prevEntry?.status === "syncing" && prevEntry.startedAt
        ? prevEntry.startedAt
        : nowMs;
  return new Map(prev).set(p.accountId, { ...p, startedAt });
}
