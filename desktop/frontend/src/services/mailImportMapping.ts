import {
  IDLE_MAIL_IMPORT_STATE,
  type MailImportJobState,
  type MailImportScanSummary,
  type MailImportStatus,
} from "../types/mailImport";

function normalizeStatus(raw: string): MailImportStatus {
  switch (raw) {
    case "scanning":
    case "running":
    case "completed":
    case "cancelled":
    case "failed":
      return raw;
    default:
      return "idle";
  }
}

export function mapSnapshot(raw: unknown): MailImportJobState {
  if (!raw || typeof raw !== "object") return IDLE_MAIL_IMPORT_STATE;
  const r = raw as Record<string, unknown>;
  return {
    jobId: String(r.jobId ?? ""),
    syncOnly: r.syncOnly === true,
    syncDestination:
      typeof r.syncDestination === "string" ? r.syncDestination : undefined,
    syncSourceJob:
      typeof r.syncSourceJob === "string" ? r.syncSourceJob : undefined,
    updatedCount: Number(r.updatedCount ?? 0),
    recoveryDone: Number(r.recoveryDone ?? 0),
    recoveryTotal: Number(r.recoveryTotal ?? 0),
    recoveredCount: Number(r.recoveredCount ?? 0),
    uploadSkipped: Number(r.uploadSkipped ?? 0),
    awaitingFolders: r.awaitingFolders === true,
    profileId: r.profileId ? String(r.profileId) : undefined,
    excludedCount: Number(r.excludedCount ?? 0),
    missingBodyCount: Number(r.missingBodyCount ?? 0),
    unavailableCount: Number(r.unavailableCount ?? 0),
    incompleteCount: Number(r.incompleteCount ?? 0),
    textOnlyCount: Number(r.textOnlyCount ?? 0),
    sources: Array.isArray(r.sources)
      ? r.sources
          .filter((row) => row && typeof row === "object")
          .map((row) => ({
            archiveName: row.archiveName ? String(row.archiveName) : undefined,
            client: String(row.client ?? ""),
            name: String(row.name ?? ""),
            accountId: String(row.accountId ?? ""),
            status: normalizeStatus(String(row.status)),
            imported: Number(row.imported ?? 0),
            updated: Number(row.updated ?? 0),
            recovered: Number(row.recovered ?? 0),
            recoveryInterrupted: row.recoveryInterrupted === true,
            skipped: Number(row.skipped ?? 0),
            failed: Number(row.failed ?? 0),
            missingBody: Number(row.missingBody ?? 0),
            unavailable: Number(row.unavailable ?? 0),
            incomplete: Number(row.incomplete ?? 0),
            textOnly: Number(row.textOnly ?? 0),
          }))
      : undefined,
    status: normalizeStatus(String(r.status ?? "idle")),
    accountId: String(r.accountId ?? ""),
    targetFolder: String(r.targetFolder ?? "archive"),
    totalFiles: Number(r.totalFiles ?? 0),
    processedFiles: Number(r.processedFiles ?? 0),
    discoveredMails: Number(r.discoveredMails ?? 0),
    importedCount: Number(r.importedCount ?? 0),
    skippedDuplicate: Number(r.skippedDuplicate ?? 0),
    failedCount: Number(r.failedCount ?? 0),
    uploading: r.uploading === true,
    uploadRequested: r.uploadRequested === true,
    pstFolders: Number(r.pstFolders ?? 0),
    skippedNonMail: Number(r.skippedNonMail ?? 0),
    uploadTotal: Number(r.uploadTotal ?? 0),
    uploadedCount: Number(r.uploadedCount ?? 0),
    alreadyRemote: Number(r.alreadyRemote ?? 0),
    uploadFailed: Number(r.uploadFailed ?? 0),
    cloudFolders: Number(r.cloudFolders ?? 0),
    totalBytes: Number(r.totalBytes ?? 0),
    processedBytes: Number(r.processedBytes ?? 0),
    currentSource: r.currentSource ? String(r.currentSource) : undefined,
    startedAtMs: Number(r.startedAtMs ?? 0),
    finishedAtMs: r.finishedAtMs ? Number(r.finishedAtMs) : undefined,
    errorMessage: r.errorMessage ? String(r.errorMessage) : undefined,
    failures: Array.isArray(r.failures)
      ? r.failures
          .filter((f) => f && typeof f === "object")
          .map((item) => {
            const f = item as Record<string, unknown>;
            return {
              source: String(f.source ?? ""),
              reason: String(f.reason ?? ""),
            };
          })
      : undefined,
  };
}

export function mapScanSummary(raw: unknown): MailImportScanSummary {
  if (!raw || typeof raw !== "object") {
    return {
      rootPaths: [],
      emlCount: 0,
      mboxCount: 0,
      pstCount: 0,
      totalFiles: 0,
      totalBytes: 0,
      subdirCount: 0,
      unsupportedSkip: 0,
    };
  }
  const r = raw as Record<string, unknown>;
  return {
    rootPaths: Array.isArray(r.rootPaths) ? r.rootPaths.map(String) : [],
    emlCount: Number(r.emlCount ?? 0),
    mboxCount: Number(r.mboxCount ?? 0),
    pstCount: Number(r.pstCount ?? 0),
    totalFiles: Number(r.totalFiles ?? 0),
    totalBytes: Number(r.totalBytes ?? 0),
    subdirCount: Number(r.subdirCount ?? 0),
    sampleSubdirs: Array.isArray(r.sampleSubdirs)
      ? r.sampleSubdirs.map(String)
      : undefined,
    unsupportedSkip: Number(r.unsupportedSkip ?? 0),
  };
}
