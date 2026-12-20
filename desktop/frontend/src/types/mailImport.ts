export type MailImportStatus =
  "idle" | "scanning" | "running" | "completed" | "cancelled" | "failed";

export interface MailImportScanSummary {
  rootPaths: string[];
  emlCount: number;
  mboxCount: number;
  pstCount: number;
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
  uploadPst: boolean;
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
  uploadRequested: boolean;
  uploading: boolean;
  pstFolders: number;
  skippedNonMail: number;
  uploadTotal: number;
  uploadedCount: number;
  alreadyRemote: number;
  uploadFailed: number;
  cloudFolders: number;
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
  uploadRequested: false,
  uploading: false,
  pstFolders: 0,
  skippedNonMail: 0,
  uploadTotal: 0,
  uploadedCount: 0,
  alreadyRemote: 0,
  uploadFailed: 0,
  cloudFolders: 0,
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
  const limit = state.uploadRequested ? 50 : 100;
  if (
    state.uploading ||
    (state.uploadRequested &&
      state.processedFiles === state.totalFiles &&
      state.totalFiles > 0)
  ) {
    const done = state.uploadedCount + state.alreadyRemote;
    return Math.min(
      99,
      50 + Math.round((50 * done) / Math.max(1, state.uploadTotal)),
    );
  }
  if (state.totalBytes > 0 && state.processedBytes > 0) {
    return Math.min(
      99,
      Math.max(
        1,
        Math.round((state.processedBytes / state.totalBytes) * limit),
      ),
    );
  }
  if (state.totalFiles > 0 && state.processedFiles > 0) {
    return Math.min(
      99,
      Math.max(
        1,
        Math.round((state.processedFiles / state.totalFiles) * limit),
      ),
    );
  }
  return state.status === "running" ? 5 : 0;
}
