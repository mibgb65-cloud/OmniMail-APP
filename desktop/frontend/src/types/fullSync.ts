export type FullSyncJobStatus =
  "idle" | "running" | "paused" | "completed" | "error";

export type FullSyncPhase = "" | "retrying";

export interface FullSyncState {
  accountId: string;
  state: FullSyncJobStatus;
  includeJunk: boolean;
  currentFolder?: string;
  currentFolderSynced?: number;
  currentFolderTotal?: number;
  phase?: string;
  fetchedCount: number;
  localSynced: number;
  remoteTotal: number;
  remainingMailboxes: number;
  pendingBodies?: number;
  lastError?: string;
  startedAt?: number;
  updatedAt?: number;
  completedAt?: number;
}

export interface ContactBackfillOutcome {
  fetchedCount: number;
  scannedBoxes: number;
  remainingBoxes: number;
}

export function normalizeFullSyncStatus(raw?: string): FullSyncJobStatus {
  if (
    raw === "running" ||
    raw === "paused" ||
    raw === "completed" ||
    raw === "error"
  ) {
    return raw;
  }
  return "idle";
}

export function isFullSyncProgressPayload(raw: unknown): raw is FullSyncState {
  if (!raw || typeof raw !== "object") return false;
  const candidate = raw as Record<string, unknown>;
  return (
    typeof candidate.accountId === "string" &&
    candidate.accountId.length > 0 &&
    typeof candidate.state === "string"
  );
}
