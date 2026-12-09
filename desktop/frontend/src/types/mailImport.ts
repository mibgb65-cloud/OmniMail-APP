export type MailImportStatus =
  "idle" | "scanning" | "running" | "completed" | "cancelled" | "failed";

export interface MailImportScanSummary {
  rootPaths: string[];
  emlCount: number;
  mboxCount: number;
  totalFiles: number;
  totalBytes: number;
  subdirCount: number;
  sampleSubdirs?: string[];
  unsupportedSkip: number;
}

export interface MailImportRequest {
  accountId: string;
  targetFolder: string;
  paths: string[];
  markAsRead: boolean;
  skipDuplicates: boolean;
  mapSubdirsToLabels: boolean;
  tagLabelName?: string;
}

export interface MailImportFailedItem {
  source: string;
  reason: string;
}

export interface MailImportJobState {
  jobId: string;
  status: MailImportStatus;
  accountId: string;
  targetFolder: string;
  totalFiles: number;
  processedFiles: number;
  discoveredMails: number;
  importedCount: number;
  skippedDuplicate: number;
  failedCount: number;
  totalBytes: number;
  processedBytes: number;
  currentSource?: string;
  startedAtMs: number;
  finishedAtMs?: number;
  errorMessage?: string;
  failures?: MailImportFailedItem[];
}

export const IDLE_MAIL_IMPORT_STATE: MailImportJobState = {
  jobId: "",
  status: "idle",
  accountId: "",
  targetFolder: "archive",
  totalFiles: 0,
  processedFiles: 0,
  discoveredMails: 0,
  importedCount: 0,
  skippedDuplicate: 0,
  failedCount: 0,
  totalBytes: 0,
  processedBytes: 0,
  startedAtMs: 0,
};

const VALID_STATUS = new Set<MailImportStatus>([
  "idle",
  "scanning",
  "running",
  "completed",
  "cancelled",
  "failed",
]);

export function isMailImportProgressPayload(
  raw: unknown,
): raw is MailImportJobState {
  if (!raw || typeof raw !== "object") return false;
  const r = raw as Record<string, unknown>;
  return (
    typeof r.status === "string" &&
    VALID_STATUS.has(r.status as MailImportStatus) &&
    typeof r.importedCount === "number"
  );
}

export function isMailImportActive(status?: MailImportStatus): boolean {
  return status === "scanning" || status === "running";
}

export function computeMailImportPercent(state: MailImportJobState): number {
  if (state.status === "completed") return 100;
  if (state.totalBytes > 0 && state.processedBytes > 0) {
    return Math.min(
      99,
      Math.max(1, Math.round((state.processedBytes / state.totalBytes) * 100)),
    );
  }
  if (state.totalFiles > 0 && state.processedFiles > 0) {
    return Math.min(
      99,
      Math.max(1, Math.round((state.processedFiles / state.totalFiles) * 100)),
    );
  }
  return state.status === "running" ? 5 : 0;
}
