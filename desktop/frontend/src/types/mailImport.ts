export type MailImportStatus =
  "idle" | "scanning" | "running" | "completed" | "cancelled" | "failed";

export interface MailImportSourceResult {
  name: string;
  client: string;
  archiveName?: string;
  accountId: string;
  status: MailImportStatus;
  imported: number;
  updated?: number;
  recovered?: number;
  recoveryInterrupted?: boolean;
  skipped: number;
  failed: number;
  missingBody?: number;
  unavailable?: number;
  incomplete?: number;
  textOnly?: number;
}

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
  keepFolders?: boolean;
  skipDuplicates: boolean;
  mapSubdirsToLabels: boolean;
  tagLabelName?: string;
}

export interface MailImportFailedItem {
  source: string;
  reason: string;
}

export interface MailImportJobState {
  profileId?: string;
  syncOnly?: boolean;
  syncSourceJob?: string;
  syncDestination?: string;
  uploadSkipped?: number;
  awaitingFolders?: boolean;
  excludedCount?: number;
  missingBodyCount?: number;
  unavailableCount?: number;
  incompleteCount?: number;
  textOnlyCount?: number;
  sources?: MailImportSourceResult[];
  jobId: string;
  status: MailImportStatus;
  accountId: string;
  targetFolder: string;
  totalFiles: number;
  processedFiles: number;
  discoveredMails: number;
  importedCount: number;
  updatedCount?: number;
  recoveryDone?: number;
  recoveryTotal?: number;
  recoveredCount?: number;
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

export { isMailImportProgressPayload } from "./mailImportPayload.ts";

export function isMailImportActive(status?: MailImportStatus): boolean {
  return status === "scanning" || status === "running";
}

export { computeMailImportPercent } from "./mailImportPercent.ts";
