import type { MailImportJobState, MailImportStatus } from "./mailImport";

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
    typeof r.importedCount === "number" &&
    optionalCount(r.importedCount) &&
    (r.syncOnly == null || typeof r.syncOnly === "boolean") &&
    (r.syncDestination == null || typeof r.syncDestination === "string") &&
    (r.syncSourceJob == null || typeof r.syncSourceJob === "string") &&
    (r.awaitingFolders == null || typeof r.awaitingFolders === "boolean") &&
    (r.profileId == null || typeof r.profileId === "string") &&
    [
      r.updatedCount,
      r.recoveryDone,
      r.recoveryTotal,
      r.recoveredCount,
      r.uploadSkipped,
      r.uploadedCount,
      r.uploadTotal,
      r.alreadyRemote,
      r.uploadFailed,
      r.failedCount,
      r.skippedDuplicate,
      r.excludedCount,
      r.missingBodyCount,
      r.unavailableCount,
      r.incompleteCount,
      r.textOnlyCount,
    ].every(optionalCount) &&
    (r.sources == null ||
      (Array.isArray(r.sources) && r.sources.every(isSourceResult))) &&
    (r.failures == null ||
      (Array.isArray(r.failures) &&
        r.failures.every(
          (f) =>
            f && typeof f.source === "string" && typeof f.reason === "string",
        )))
  );
}

function optionalCount(value: unknown) {
  return (
    value == null ||
    (typeof value === "number" && Number.isSafeInteger(value) && value >= 0)
  );
}

function isSourceResult(item: unknown) {
  if (!item || typeof item !== "object") return false;
  const row = item as Record<string, unknown>;
  return (
    typeof row.name === "string" &&
    typeof row.client === "string" &&
    typeof row.accountId === "string" &&
    (row.archiveName == null || typeof row.archiveName === "string") &&
    VALID_STATUS.has(row.status as MailImportStatus) &&
    (row.recoveryInterrupted == null ||
      typeof row.recoveryInterrupted === "boolean") &&
    [
      row.updated,
      row.recovered,
      row.missingBody,
      row.unavailable,
      row.incomplete,
      row.textOnly,
    ].every(optionalCount) &&
    [row.imported, row.failed, row.skipped].every(
      (n) => typeof n === "number" && Number.isSafeInteger(n) && n >= 0,
    )
  );
}
