import { getCurrentLanguage, t } from "../i18n";
import type { MailImportJobState } from "../types/mailImport";
import type { ToastNotice } from "../types/ui";

export function importCount(count: number) {
  return count.toLocaleString(getCurrentLanguage());
}

function resultTitle(job: MailImportJobState, omitted: number) {
  if (job.importedCount && job.updatedCount)
    return t("mailImport.importedAndUpdated", {
      imported: importCount(job.importedCount),
      updated: importCount(job.updatedCount),
    });
  if (job.importedCount)
    return t("mailImport.toastDoneTitle", {
      imported: importCount(job.importedCount),
    });
  if (job.updatedCount)
    return t("mailImport.mailUpdated", {
      count: importCount(job.updatedCount),
    });
  if (job.status === "failed") return t("mailImport.toastFailedTitle");
  if (job.skippedDuplicate)
    return omitted
      ? t("mailImport.skippedMail", {
          count: importCount(job.skippedDuplicate),
        })
      : t("mailImport.noNewMail");
  return t(omitted ? "mailImport.toastFailedTitle" : "mailImport.noMail");
}

export function clientSummary(job: MailImportJobState) {
  const omitted =
    (job.unavailableCount ?? 0) + (job.missingBodyCount ?? 0) + job.failedCount;
  const incomplete = job.incompleteCount ?? 0;
  const interrupted = job.sources?.some((row) => row.recoveryInterrupted);
  const stopped = job.status === "cancelled";
  const failed = job.status === "failed";
  const title = resultTitle(job, omitted || incomplete);
  const detail = interrupted
    ? t("mailImport.recoveryInterrupted")
    : !job.importedCount &&
        !job.updatedCount &&
        !job.skippedDuplicate &&
        omitted
      ? undefined
      : omitted
        ? t("mailImport.toastSomeMissing")
        : incomplete
          ? t("mailImport.toastMissingAttachments")
          : job.textOnlyCount
            ? t("mailImport.textOnly", {
                count: importCount(job.textOnlyCount),
              })
            : undefined;
  const tone: ToastNotice["tone"] = failed
    ? "danger"
    : stopped
      ? "info"
      : omitted || incomplete || interrupted
        ? "warning"
        : "success";
  return { title, detail, tone, omitted };
}

export function importNotice(
  job: MailImportJobState,
  showResults?: () => void,
): Omit<ToastNotice, "id"> {
  if (job.syncOnly || job.awaitingFolders) {
    const issue = job.status === "failed" || job.uploadFailed > 0;
    return {
      tone: issue
        ? "warning"
        : job.awaitingFolders || job.status === "cancelled"
          ? "info"
          : "success",
      title: job.awaitingFolders ? t("mailImport.confirmSync") : syncTitle(job),
      actionLabel: showResults ? t("mailImport.viewResult") : undefined,
      onAction: showResults,
    };
  }
  if (job.status === "cancelled") {
    return {
      tone: "info",
      title: job.importedCount
        ? t("mailImport.toastCancelledTitle", {
            imported: importCount(job.importedCount),
          })
        : t("mailImport.stopped"),
    };
  }
  if (job.sources?.length) {
    const { tone, title, detail } = clientSummary(job);
    return {
      tone,
      title,
      detail,
      actionLabel: showResults ? t("mailImport.viewResult") : undefined,
      onAction: showResults,
    };
  }
  if (job.status === "failed")
    return {
      tone: "danger",
      title: t("mailImport.toastFailedTitle"),
      detail: job.errorMessage,
    };
  const upload =
    job.uploadRequested &&
    (job.uploadTotal || job.cloudFolders || job.uploadFailed);
  const details = [
    upload &&
      t("mailImport.uploadResult", {
        uploaded: importCount(job.uploadedCount),
        existing: importCount(job.alreadyRemote),
        failed: importCount(job.uploadFailed),
      }),
    !upload &&
      job.skippedDuplicate &&
      (job.importedCount || job.updatedCount) &&
      t("mailImport.skippedMail", { count: importCount(job.skippedDuplicate) }),
    job.incompleteCount &&
      t("mailImport.attachmentMissing", {
        count: importCount(job.incompleteCount),
      }),
    job.failedCount &&
      (job.importedCount || job.updatedCount || job.skippedDuplicate) &&
      t("mailImport.failedImport", { count: importCount(job.failedCount) }),
  ];
  return {
    tone:
      job.uploadFailed || job.failedCount || job.incompleteCount
        ? "warning"
        : "success",
    title:
      upload && !job.importedCount && !job.updatedCount
        ? syncTitle(job)
        : resultTitle(job, job.failedCount),
    detail: details.filter(Boolean).join(" · ") || undefined,
  };
}

export function syncTitle(job: MailImportJobState) {
  if (job.status === "cancelled") return t("mailImport.syncStopped");
  if (job.status === "failed" || job.uploadFailed > 0)
    return t(
      job.uploadedCount + job.alreadyRemote + job.cloudFolders > 0
        ? "mailImport.syncPartial"
        : "mailImport.syncFailed",
    );
  return job.uploadedCount + job.alreadyRemote > 0
    ? t("mailImport.syncDone", {
        count: importCount(job.uploadedCount + job.alreadyRemote),
      })
    : t("mailImport.foldersDone", { count: importCount(job.cloudFolders) });
}
